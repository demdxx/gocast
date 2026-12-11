// Copyright (c) 2014 Dmitry Ponomarev <demdxx@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of
// this software and associated documentation files (the "Software"), to deal in
// the Software without restriction, including without limitation the rights to
// use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
// the Software, and to permit persons to whom the Software is furnished to do so,
// subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
// FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
// COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
// IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
// CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

package gocast

import (
	"context"
	"encoding/json"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// TryCopyStruct convert any input type into the target structure
func TryCopyStruct(dst, src any, tags ...string) (err error) {
	return TryCopyStructContext(context.Background(), dst, src, tags...)
}

// TryCopyStructContext convert any input type into the target structure
func TryCopyStructContext(ctx context.Context, dst, src any, tags ...string) (err error) {
	if dst == nil || src == nil {
		if dst == nil {
			return wrapError(ErrInvalidParams, "TryCopyStructContext `destination` parameter is nil")
		}
		return wrapError(ErrInvalidParams, "TryCopyStructContext `source` parameter is nil")
	}

	if sintf, ok := dst.(CastSetter); ok {
		if sintf.CastSet(ctx, src) == nil {
			return nil
		}
	}

	// Set time value in case of time.Time type as destination target
	switch dst.(type) {
	case time.Time, *time.Time:
		return setFieldTimeValue(reflect.ValueOf(dst), src)
	}

	var (
		destVal        = reflectTarget(reflect.ValueOf(dst))
		destType       = destVal.Type()
		destFieldTypes = ReflectStructFields(destType)
		srcVal         = reflectTarget(reflect.ValueOf(src))
		names          []string
		v              any
	)

	// Check source type is map or struct, otherwise return error unsupported type
	if srcVal.Kind() != reflect.Map && srcVal.Kind() != reflect.Struct {
		return wrapError(ErrUnsupportedSourceType, srcVal.Kind().String())
	}

	// Iterate over destination fields and set values from source
	for _, ft := range destFieldTypes {
		field := destVal.FieldByName(ft.Name)
		if !field.CanSet() {
			continue
		}

		// Get passable field names
		if names = fieldNames(ft, tags...); len(names) < 1 {
			continue
		}

		// Get value from map or struct
		if srcVal.Kind() == reflect.Map {
			v = reflectMapValueByStringKeys(srcVal, names)
		} else {
			v, _ = ReflectStructFieldValue(srcVal, names...)
		}

		// Set field value
		if v == nil {
			err = setFieldValueReflect(ctx, field, reflect.Zero(field.Type()))
		} else {
			switch field.Kind() {
			case reflect.Struct:
				err = TryCopyStructContext(ctx, field.Addr().Interface(), v, tags...)
			default:
				var (
					vl any
					ok = false
				)
				if setter, _ := field.Interface().(CastSetter); setter != nil {
					err = setter.CastSet(ctx, v)
					ok = true
				} else if field.CanAddr() {
					if setter, _ := field.Addr().Interface().(CastSetter); setter != nil {
						err = setter.CastSet(ctx, v)
						ok = true
					}
				}
				if !ok {
					if vl, err = TryToTypeContext(ctx, v, field.Type(), tags...); err == nil {
						val := reflect.ValueOf(vl)
						if val.Kind() == reflect.Ptr && field.Kind() != reflect.Ptr {
							val = val.Elem()
						}
						err = setFieldValueReflect(ctx, field, val)
					}
				}
			}
		}

		if err != nil {
			err = wrapError(err, ft.Name)
			break
		}
	}

	return err
}

// Struct convert any input type into the target structure
func Struct[R any](src any, tags ...string) (R, error) {
	return StructContext[R](context.Background(), src, tags...)
}

// StructContext convert any input type into the target structure
func StructContext[R any](ctx context.Context, src any, tags ...string) (R, error) {
	var res R
	err := TryCopyStructContext(ctx, &res, src, tags...)
	return res, err
}

// StructFieldNames returns the field names from the structure
func StructFieldNames(st any, tag string) []string {
	s := reflectTarget(reflect.ValueOf(st))
	return ReflectStructFieldNames(s.Type(), tag)
}

// ReflectStructFieldNames returns the field names from the structure
func ReflectStructFieldNames(t reflect.Type, tag string) []string {
	if t.Kind() != reflect.Struct {
		return nil
	}
	fields := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		tfield := t.Field(i)
		if tfield.Anonymous && tfield.Type.Kind() == reflect.Struct {
			fields = append(fields, ReflectStructFieldNames(tfield.Type, tag)...)
		} else {
			fname, _ := fieldName(tfield, tag)
			if fname != "" && fname != "-" {
				fields = append(fields, fname)
			}
		}
	}
	return fields
}

// StructAllFieldNames returns the field names from the structure including names from tags
func StructAllFieldNames(st any, tags ...string) map[string][]string {
	return StructAllFieldNamesContext(context.Background(), st, tags...)
}

// StructAllFieldNamesContext returns the field names from the structure including names from tags
func StructAllFieldNamesContext(ctx context.Context, st any, tags ...string) map[string][]string {
	return ReflectStructAllFieldNamesContext(ctx, reflectTarget(reflect.ValueOf(st)).Type(), tags...)
}

// ReflectStructAllFieldNames returns the field names from the structure including names from tags
func ReflectStructAllFieldNames(t reflect.Type, tags ...string) map[string][]string {
	return ReflectStructAllFieldNamesContext(context.Background(), t, tags...)
}

// ReflectStructAllFieldNamesContext returns the field names from the structure including names from tags
func ReflectStructAllFieldNamesContext(ctx context.Context, t reflect.Type, tags ...string) map[string][]string {
	if t.Kind() != reflect.Struct {
		return nil
	}
	fields := make(map[string][]string, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		tfield := t.Field(i)
		if fnames := fieldNameAndTags(tfield, tags...); len(fnames) > 0 {
			fields[tfield.Name] = fnames
		}
	}
	return fields
}

// StructFieldTags returns Map with key->tag matching
func StructFieldTags(st any, tag string) map[string]string {
	fields := map[string]string{}
	keys, values := StructFieldTagsUnsorted(st, tag)

	for i, k := range keys {
		fields[k] = values[i]
	}
	return fields
}

// StructFieldTagsUnsorted returns field names and tag targets separately
func StructFieldTagsUnsorted(st any, tag string) ([]string, []string) {
	return ReflectStructFieldTagsUnsorted(reflectTarget(reflect.ValueOf(st)).Type(), tag)
}

// ReflectStructFieldTagsUnsorted returns field names and tag targets separately
func ReflectStructFieldTagsUnsorted(t reflect.Type, tag string) ([]string, []string) {
	if t.Kind() != reflect.Struct {
		return nil, nil
	}

	var (
		keys = make([]string, 0, t.NumField())
		tags = make([]string, 0, t.NumField())
	)

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			k, v := ReflectStructFieldTagsUnsorted(f.Type, tag)
			keys = append(keys, k...)
			tags = append(tags, v...)
		} else {
			tag := strings.TrimSuffix(fieldTag(f, tag), ",omitempty")
			if len(tag) > 0 && tag != "-" {
				keys = append(keys, f.Name)
				tags = append(tags, tag)
			}
		}
	}
	return keys, tags
}

// ReflectStructFields returns the field names from the structure
func ReflectStructFields(t reflect.Type) []reflect.StructField {
	if t.Kind() != reflect.Struct {
		return nil
	}
	fields := make([]reflect.StructField, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		tfield := t.Field(i)
		if tfield.Anonymous && tfield.Type.Kind() == reflect.Struct {
			fields = append(fields, ReflectStructFields(tfield.Type)...)
		} else {
			fields = append(fields, tfield)
		}
	}
	return fields
}

// StructFieldValue returns the value of the struct field
func StructFieldValue(st any, names ...string) (any, error) {
	structVal := reflectTarget(reflect.ValueOf(st))
	return ReflectStructFieldValue(structVal, names...)
}

// ReflectStructFieldValue returns the value of the struct field
func ReflectStructFieldValue(st reflect.Value, names ...string) (any, error) {
	structVal := reflectTarget(st)
	structType := structVal.Type()
	for _, name := range names {
		if sf, ok := structType.FieldByName(name); ok {
			// FieldByIndexErr does not panic on nil embedded pointers
			if field, err := structVal.FieldByIndexErr(sf.Index); err == nil && field.CanInterface() {
				return field.Interface(), nil
			}
		}
	}
	return nil, wrapError(ErrStructFieldNameUndefined, strings.Join(names, ", "))
}

// SetStructFieldValue puts value into the struct field
func SetStructFieldValue(ctx context.Context, st any, name string, value any) (err error) {
	s := reflectTarget(reflect.ValueOf(st))
	t := s.Type()
	if _, ok := t.FieldByName(name); ok {
		field := s.FieldByName(name)
		if !field.CanSet() {
			return wrapError(ErrStructFieldValueCantBeChanged, name)
		}
		err = setFieldValue(ctx, field, value)
		return err
	}
	return wrapError(ErrStructFieldNameUndefined, name)
}

// IsStruct returns true if the value is a struct
func IsStruct(v any) bool {
	return v != nil && reflect.TypeOf(v).Kind() == reflect.Struct
}

///////////////////////////////////////////////////////////////////////////////
/// MARK: Helpers
///////////////////////////////////////////////////////////////////////////////

var fieldNameArr = []string{"field", "schema", "sql", "json", "xml", "yaml"}

func setFieldValue(ctx context.Context, field reflect.Value, value any) (err error) {
	switch field.Interface().(type) {
	case time.Time, *time.Time:
		err = setFieldTimeValue(field, value)
	default:
		if setter, _ := field.Interface().(CastSetter); setter != nil {
			return setter.CastSet(ctx, value)
		} else if field.CanAddr() {
			if setter, _ := field.Addr().Interface().(CastSetter); setter != nil {
				return setter.CastSet(ctx, value)
			} else if vl := reflect.ValueOf(value); field.Kind() == vl.Kind() || field.Kind() == reflect.Interface {
				field.Set(vl)
			} else {
				return wrapError(ErrUnsupportedType, field.Type().String())
			}
		} else if vl := reflect.ValueOf(value); field.Kind() == vl.Kind() || field.Kind() == reflect.Interface {
			field.Set(vl)
		} else {
			return wrapError(ErrUnsupportedType, field.Type().String())
		}
	}
	return err
}

func setFieldValueNoCastSetter(ctx context.Context, field reflect.Value, value any, autoCast ...bool) (err error) {
	switch field.Interface().(type) {
	case time.Time, *time.Time:
		err = setFieldTimeValue(field, value)
	default:
		vl := reflect.ValueOf(value)
		if field.Kind() == vl.Kind() || field.Kind() == reflect.Interface {
			field.Set(vl)
		} else if len(autoCast) > 0 && autoCast[0] {
			if nval, err := ReflectTryToTypeContext(ctx, vl, field.Type(), true); err == nil {
				val := reflect.ValueOf(nval)
				if val.Kind() == reflect.Ptr && field.Kind() != reflect.Ptr {
					val = val.Elem()
				}
				field.Set(val)
			} else {
				return wrapError(ErrUnsupportedType, field.Type().String())
			}
		} else {
			return wrapError(ErrUnsupportedType, field.Type().String())
		}
	}
	return err
}

func setFieldValueReflect(ctx context.Context, field, value reflect.Value) (err error) {
	switch field.Interface().(type) {
	case time.Time, *time.Time:
		err = setFieldTimeValue(field, value.Interface())
	default:
		if setter, _ := field.Interface().(CastSetter); setter != nil {
			return setter.CastSet(ctx, value.Interface())
		} else if field.CanAddr() {
			if setter, _ := field.Addr().Interface().(CastSetter); setter != nil {
				return setter.CastSet(ctx, value.Interface())
			} else if field.Kind() == value.Kind() || field.Kind() == reflect.Interface {
				field.Set(value)
			} else {
				return wrapError(ErrUnsupportedType, field.Type().String())
			}
		} else if field.Kind() == value.Kind() || field.Kind() == reflect.Interface {
			field.Set(value)
		} else {
			return wrapError(ErrUnsupportedType, field.Type().String())
		}
	}
	return err
}

func setFieldTimeValue(field reflect.Value, value any) (err error) {
	switch v := value.(type) {
	case nil:
		s := reflectTarget(field)
		s.Set(reflect.ValueOf(time.Time{}))
	case time.Time:
		s := reflectTarget(field)
		s.Set(reflect.ValueOf(v))
	case *time.Time:
		s := reflectTarget(field)
		s.Set(reflect.ValueOf(*v))
	case string:
		var tm time.Time
		if tm, err = ParseTime(v); err == nil {
			s := reflectTarget(field)
			s.Set(reflect.ValueOf(tm))
		}
	default:
		tm, ok, terr := timeFromNumber(value)
		switch {
		case !ok:
			err = wrapError(ErrUnsupportedType, field.String())
		case terr != nil:
			err = terr
		default:
			s := reflectTarget(field)
			s.Set(reflect.ValueOf(tm))
		}
	}
	return err
}

// timeFromNumber converts Unix seconds given as any integer, float (with
// fractional seconds) or json.Number into time. ok is false for other types.
func timeFromNumber(value any) (tm time.Time, ok bool, err error) {
	switch v := value.(type) {
	case int:
		return time.Unix(int64(v), 0), true, nil
	case int8:
		return time.Unix(int64(v), 0), true, nil
	case int16:
		return time.Unix(int64(v), 0), true, nil
	case int32:
		return time.Unix(int64(v), 0), true, nil
	case int64:
		return time.Unix(v, 0), true, nil
	case uint:
		return time.Unix(int64(v), 0), true, nil
	case uint8:
		return time.Unix(int64(v), 0), true, nil
	case uint16:
		return time.Unix(int64(v), 0), true, nil
	case uint32:
		return time.Unix(int64(v), 0), true, nil
	case uint64:
		return time.Unix(int64(v), 0), true, nil
	case float32:
		tm, err = timeFromFloat(float64(v))
		return tm, true, err
	case float64:
		tm, err = timeFromFloat(v)
		return tm, true, err
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return time.Unix(i, 0), true, nil
		}
		f, err := v.Float64()
		if err != nil {
			return time.Time{}, true, err
		}
		tm, err = timeFromFloat(f)
		return tm, true, err
	}
	return time.Time{}, false, nil
}

func timeFromFloat(f float64) (time.Time, error) {
	if !floatFitsInt(f, true, 64) { // also rejects NaN and Inf
		return time.Time{}, rangeError("Unix", strconv.FormatFloat(f, 'g', -1, 64))
	}
	sec, frac := math.Modf(f)
	return time.Unix(int64(sec), int64(math.Round(frac*1e9))), nil
}

func fieldNames(f reflect.StructField, tags ...string) []string {
	if len(tags) > 0 {
		names := fieldTagArr(f, tags[0])
		switch names[0] {
		case "", "-":
			return []string{f.Name}
		default:
		}
		return []string{names[0], f.Name}
	}
	return []string{f.Name, f.Name}
}

func fieldNameFromTags(f reflect.StructField, tags ...string) (name string, omitempty bool) {
	if len(tags) == 0 {
		return f.Name, false
	}
	return fieldName(f, tags[0])
}

func fieldName(f reflect.StructField, tag string) (name string, omitempty bool) {
	names := fieldTagArr(f, tag)
	name = names[0]
	if len(names) > 1 && names[len(names)-1] == "omitempty" {
		omitempty = true
	}
	if name == "" {
		name = f.Name
	}
	return name, omitempty
}

func fieldTagArr(f reflect.StructField, tag string) []string {
	return strings.Split(fieldTag(f, tag), ",")
}

func fieldTag(f reflect.StructField, tag string) string {
	if tag == "-" {
		return f.Name
	}
	var (
		fields string
		tags   []string
	)
	if tag != "" {
		tags = strings.Split(tag, ",")
	} else {
		tags = fieldNameArr
	}
	for _, k := range tags {
		fields = f.Tag.Get(k)
		if fields != "" {
			break
		}
	}
	if fields != "" {
		if fields == "-" {
			return ""
		}
		return fields
	}
	return f.Name
}

func fieldNameAndTags(f reflect.StructField, tags ...string) []string {
	names := []string{f.Name}
	if len(tags) == 0 {
		return names
	}
	deDup := map[string]bool{f.Name: true}
	for _, tag := range tags {
		if tag == "-" || tag == "" {
			continue
		}
		if tagName := strings.TrimSuffix(f.Tag.Get(tag), ",omitempty"); tagName != "" && tagName != "-" && !deDup[tagName] {
			deDup[tagName] = true
			names = append(names, tagName)
		}
	}
	return names
}
