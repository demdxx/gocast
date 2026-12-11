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
		destVal = reflectTarget(reflect.ValueOf(dst))
		srcVal  = reflectTarget(reflect.ValueOf(src))
		keyIdx  mapKeyIndex
	)

	// Check source type is map or struct, otherwise return error unsupported type
	if srcVal.Kind() != reflect.Map && srcVal.Kind() != reflect.Struct {
		return wrapError(ErrUnsupportedSourceType, srcVal.Kind().String())
	}
	if destVal.Kind() != reflect.Struct {
		return nil // nothing to fill, as before
	}

	// Iterate over destination fields and set values from source
	plan := structCopyPlan(destVal.Type(), tags)
	for i := range plan {
		f := &plan[i]
		field, ferr := destVal.FieldByIndexErr(f.index)
		if ferr != nil || !field.CanSet() {
			continue
		}

		// Get value from map or struct
		v := f.sourceValue(srcVal, &keyIdx)

		// Set field value
		switch {
		case v == nil:
			zero := reflect.Zero(field.Type())
			if setter := f.castSetter(field); setter != nil && !f.isTime {
				err = setter.CastSet(ctx, zero.Interface())
			} else {
				err = f.setValue(field, zero)
			}
		case field.Kind() == reflect.Struct:
			err = TryCopyStructContext(ctx, field.Addr().Interface(), v, tags...)
		default:
			if setter := f.castSetter(field); setter != nil {
				err = setter.CastSet(ctx, v)
			} else {
				var vl any
				if vl, err = TryToTypeContext(ctx, v, field.Type(), tags...); err == nil {
					val := reflect.ValueOf(vl)
					if val.Kind() == reflect.Pointer && field.Kind() != reflect.Pointer {
						val = val.Elem()
					}
					err = f.setValue(field, val)
				}
			}
		}

		if err != nil {
			return wrapError(err, f.name)
		}
	}

	return nil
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
				if val.Kind() == reflect.Pointer && field.Kind() != reflect.Pointer {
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

// fieldNames returns the source keys a destination field is looked up by,
// in priority order. It returns nil when the tag excludes the field ("-").
func fieldNames(f reflect.StructField, tags ...string) []string {
	if len(tags) == 0 {
		return []string{f.Name}
	}
	name, _, skip := fieldTagName(f, tags[0])
	switch {
	case skip:
		return nil
	case name == "-", name == f.Name:
		return []string{f.Name}
	}
	return []string{name, f.Name}
}

func fieldNameFromTags(f reflect.StructField, tags ...string) (name string, omitempty bool) {
	if len(tags) == 0 {
		return f.Name, false
	}
	return fieldName(f, tags[0])
}

// fieldName returns the key of the field for the given tag list and whether
// it is marked omitempty. The name is empty when the tag excludes the field.
func fieldName(f reflect.StructField, tag string) (name string, omitempty bool) {
	name, omitempty, _ = fieldTagName(f, tag)
	return name, omitempty
}

// fieldTagName parses the field tag without allocating. skip reports
// that the tag explicitly excludes the field (`json:"-"`).
func fieldTagName(f reflect.StructField, tag string) (name string, omitempty, skip bool) {
	raw := fieldTag(f, tag)
	if raw == "" {
		return "", false, true
	}
	name, opts, _ := strings.Cut(raw, ",")
	omitempty = opts == "omitempty" || strings.HasSuffix(opts, ",omitempty")
	if name == "" {
		name = f.Name
	}
	return name, omitempty, false
}

// fieldTag returns the value of the first non-empty tag from the comma
// separated tag list (or the default list), f.Name when there is none,
// and "" when the field is excluded with "-".
func fieldTag(f reflect.StructField, tag string) string {
	if tag == "-" {
		return f.Name
	}
	var value string
	if tag == "" {
		for _, k := range fieldNameArr {
			if value = f.Tag.Get(k); value != "" {
				break
			}
		}
	} else {
		for rest := tag; rest != "" && value == ""; {
			var k string
			k, rest, _ = strings.Cut(rest, ",")
			value = f.Tag.Get(k)
		}
	}
	switch value {
	case "":
		return f.Name
	case "-":
		return ""
	}
	return value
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
