package gocast

import (
	"reflect"
	"sync"
	"time"
)

// structCopyField describes how one destination field of TryCopyStruct is
// filled. It is computed once per (type, tag) and cached.
type structCopyField struct {
	name  string          // Go field name, used in errors
	index []int           // path from the destination struct to the field
	names []string        // source keys in priority order
	keys  []reflect.Value // names as reflect values, for string-keyed maps

	// dynamic is set for interface fields: whether they hold a time or a
	// CastSetter depends on the stored value, so it is checked at runtime.
	dynamic bool
	isTime  bool // time.Time or *time.Time
	setter  fieldSetter
}

type fieldSetter uint8

const (
	setterNone  fieldSetter = iota
	setterValue             // the field type implements CastSetter
	setterAddr              // the pointer to the field implements CastSetter
)

type structPlanKey struct {
	t      reflect.Type
	tag    string
	hasTag bool
}

var (
	structPlans    sync.Map // structPlanKey -> []structCopyField
	castSetterType = reflect.TypeOf((*CastSetter)(nil)).Elem()
	timeType       = reflect.TypeOf(time.Time{})
	timePtrType    = reflect.TypeOf((*time.Time)(nil))
)

// structCopyPlan returns the cached copy plan of the struct type t.
func structCopyPlan(t reflect.Type, tags []string) []structCopyField {
	key := structPlanKey{t: t, hasTag: len(tags) > 0}
	if key.hasTag {
		key.tag = tags[0]
	}
	if plan, ok := structPlans.Load(key); ok {
		return plan.([]structCopyField)
	}
	fields := ReflectStructFields(t)
	plan := make([]structCopyField, 0, len(fields))
	for _, ft := range fields {
		// Resolve the field the same way FieldByName does on the value:
		// promoted and ambiguous names behave as before.
		sf, ok := t.FieldByName(ft.Name)
		if !ok || !sf.IsExported() {
			continue
		}
		names := fieldNames(ft, tags...)
		if len(names) == 0 {
			continue
		}
		f := structCopyField{
			name:    ft.Name,
			index:   sf.Index,
			names:   names,
			keys:    make([]reflect.Value, len(names)),
			dynamic: sf.Type.Kind() == reflect.Interface,
			isTime:  sf.Type == timeType || sf.Type == timePtrType,
		}
		for i, n := range names {
			f.keys[i] = reflect.ValueOf(n)
		}
		switch {
		case sf.Type.Implements(castSetterType):
			f.setter = setterValue
		case reflect.PointerTo(sf.Type).Implements(castSetterType):
			f.setter = setterAddr
		}
		plan = append(plan, f)
	}
	actual, _ := structPlans.LoadOrStore(key, plan)
	return actual.([]structCopyField)
}

// castSetter returns the CastSetter of the field, if any.
func (f *structCopyField) castSetter(field reflect.Value) CastSetter {
	switch {
	case f.dynamic:
		if setter, _ := field.Interface().(CastSetter); setter != nil {
			return setter
		}
		if field.CanAddr() {
			setter, _ := field.Addr().Interface().(CastSetter)
			return setter
		}
	case f.setter == setterValue:
		return field.Interface().(CastSetter)
	case f.setter == setterAddr && field.CanAddr():
		return field.Addr().Interface().(CastSetter)
	}
	return nil
}

// sourceValue returns the value stored in the map or struct src under the
// first matching key of the field.
func (f *structCopyField) sourceValue(src reflect.Value, idx *mapKeyIndex) any {
	if src.Kind() != reflect.Map {
		v, _ := ReflectStructFieldValue(src, f.names...)
		return v
	}
	keyType := src.Type().Key()
	for i, k := range f.keys {
		switch keyType.Kind() {
		case reflect.String:
			if keyType != k.Type() {
				k = k.Convert(keyType)
			}
			if v := src.MapIndex(k); v.IsValid() {
				return v.Interface()
			}
			continue
		case reflect.Interface:
			// Fast path: the key is stored as a plain string.
			if v := src.MapIndex(k); v.IsValid() {
				return v.Interface()
			}
		}
		// Other keys are matched by their string form.
		if v := idx.lookup(src, f.names[i]); v.IsValid() {
			return v.Interface()
		}
	}
	return nil
}

// mapKeyIndex lazily maps the string form of every key of a map to its value,
// so that a map with non-string keys is scanned once per copy, not per field.
type mapKeyIndex struct {
	built bool
	keys  map[string]reflect.Value
}

func (idx *mapKeyIndex) lookup(src reflect.Value, name string) reflect.Value {
	if !idx.built {
		idx.built = true
		idx.keys = make(map[string]reflect.Value, src.Len())
		for it := src.MapRange(); it.Next(); {
			k := Str(it.Key().Interface())
			if _, exists := idx.keys[k]; !exists {
				idx.keys[k] = it.Value()
			}
		}
	}
	return idx.keys[name]
}

// setValue puts value into the field, like setFieldValueReflect, using the
// cached type information instead of boxing the field.
func (f *structCopyField) setValue(field, value reflect.Value) error {
	if f.isTime {
		if !value.IsValid() || (value.Kind() == reflect.Pointer && value.IsNil()) {
			field.Set(reflect.Zero(field.Type()))
			return nil
		}
		if field.Kind() == reflect.Pointer && field.IsNil() {
			field.Set(reflect.New(timeType))
		}
		return setFieldTimeValue(field, value.Interface())
	}
	if field.Kind() == value.Kind() || field.Kind() == reflect.Interface {
		field.Set(value)
		return nil
	}
	return wrapError(ErrUnsupportedType, field.Type().String())
}

// mapField describes how one source struct field is emitted by the map
// conversions. It is computed once per (type, tag) and cached.
type mapField struct {
	index     int
	name      string
	omitempty bool
}

var mapPlans sync.Map // structPlanKey -> []mapField

// structMapPlan returns the cached list of exported, not excluded fields of
// the struct type t with their map keys.
func structMapPlan(t reflect.Type, tags []string) []mapField {
	key := structPlanKey{t: t, hasTag: len(tags) > 0}
	if key.hasTag {
		key.tag = tags[0]
	}
	if plan, ok := mapPlans.Load(key); ok {
		return plan.([]mapField)
	}
	plan := make([]mapField, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		if name, omitempty := fieldNameFromTags(sf, tags...); name != "" {
			plan = append(plan, mapField{index: i, name: name, omitempty: omitempty})
		}
	}
	actual, _ := mapPlans.LoadOrStore(key, plan)
	return actual.([]mapField)
}
