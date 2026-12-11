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
	"fmt"
	"reflect"
	"strconv"
)

// TryTo cast any input type into the target
func TryTo(v, to any, tags ...string) (any, error) {
	return TryToContext(context.Background(), v, to, tags...)
}

// TryToContext cast any input type into the target
func TryToContext(ctx context.Context, v, to any, tags ...string) (any, error) {
	if v == nil {
		return nil, nil
	}
	return TryToTypeContext(ctx, v, reflect.TypeOf(to), tags...)
}

// TryTo cast any input type into the target
func To(v, to any, tags ...string) any {
	val, _ := TryTo(v, to, tags...)
	return val
}

// TryToType cast any input type into the target reflection
func TryToType(v any, t reflect.Type, tags ...string) (any, error) {
	return TryToTypeContext(context.Background(), v, t, tags...)
}

// TryToTypeContext cast any input type into the target reflection
func TryToTypeContext(ctx context.Context, v any, t reflect.Type, tags ...string) (any, error) {
	if v == nil {
		return nil, nil
	}
	val := reflect.ValueOf(v)
	if t == nil { // In case of type is ANY make a copy of data
		if k := val.Kind(); k == reflect.Struct || k == reflect.Map || k == reflect.Slice || k == reflect.Array {
			return ReflectTryToTypeContext(ctx, val, val.Type(), true, tags...)
		}
		return v, nil
	}
	return ReflectTryToTypeContext(ctx, val, t, true, tags...)
}

// ToType cast any input type into the target reflection
func ToType(v any, t reflect.Type, tags ...string) any {
	val, _ := TryToType(v, t, tags...)
	return val
}

// ReflectTryToType converts reflection value to reflection type or returns error
func ReflectTryToType(v reflect.Value, t reflect.Type, recursive bool, tags ...string) (any, error) {
	return ReflectTryToTypeContext(context.Background(), v, t, recursive, tags...)
}

// ReflectTryToTypeContext converts reflection value to reflection type or returns error
func ReflectTryToTypeContext(ctx context.Context, srcVal reflect.Value, t reflect.Type, recursive bool, tags ...string) (any, error) {
	v := reflectTarget(srcVal)
	if !v.IsValid() {
		switch t.Kind() {
		case reflect.Ptr, reflect.Interface, reflect.Map, reflect.Slice, reflect.Array, reflect.Chan, reflect.Func:
			return nil, nil
		default:
			return nil, wrapError(ErrInvalidParams, "ReflectTryToTypeContext: `srcVal` is invalid")
		}
	}
	if v.Type() == t {
		if k := t.Kind(); k != reflect.Struct &&
			k != reflect.Map &&
			k != reflect.Array && k != reflect.Slice &&
			k != reflect.Interface && k != reflect.Pointer {
			return v.Interface(), nil
		}
	}
	var err error
	switch t.Kind() {
	case reflect.String:
		if stringer, _ := srcVal.Interface().(fmt.Stringer); stringer != nil {
			return asType(stringer.String(), t), nil
		}
		str, err := TryStr(v.Interface())
		return asType(str, t), err
	case reflect.Bool:
		return asType(Bool(v.Interface()), t), nil
	case reflect.Int:
		return numberAs[int](v.Interface(), t)
	case reflect.Int8:
		return numberAs[int8](v.Interface(), t)
	case reflect.Int16:
		return numberAs[int16](v.Interface(), t)
	case reflect.Int32:
		return numberAs[int32](v.Interface(), t)
	case reflect.Int64:
		return numberAs[int64](v.Interface(), t)
	case reflect.Uint:
		return numberAs[uint](v.Interface(), t)
	case reflect.Uint8:
		return numberAs[uint8](v.Interface(), t)
	case reflect.Uint16:
		return numberAs[uint16](v.Interface(), t)
	case reflect.Uint32:
		return numberAs[uint32](v.Interface(), t)
	case reflect.Uint64:
		return numberAs[uint64](v.Interface(), t)
	case reflect.Uintptr:
		return numberAs[uintptr](v.Interface(), t)
	case reflect.Float32:
		return numberAs[float32](v.Interface(), t)
	case reflect.Float64:
		return numberAs[float64](v.Interface(), t)
	case reflect.Slice, reflect.Array:
		slice := reflect.New(t)
		if err = TryToAnySliceContext(ctx, slice.Interface(), v.Interface(), tags...); err == nil {
			return slice.Elem().Interface(), nil
		}
	case reflect.Map:
		mp := reflect.MakeMap(t).Interface()
		if err = ToMapContext(ctx, mp, v.Interface(), recursive, tags...); err == nil {
			return mp, nil
		}
	case reflect.Interface:
		return v.Interface(), nil
	case reflect.Pointer:
		var (
			vl    any
			tElem = t.Elem()
		)
		if tElem.Kind() == reflect.Struct {
			newVal := reflect.New(tElem)
			if err = TryCopyStructContext(ctx, newVal.Interface(), v.Interface(), tags...); err == nil {
				return newVal.Interface(), nil
			}
		} else if vl, err = ReflectTryToTypeContext(ctx, v, tElem, true, tags...); err == nil {
			newVal := reflect.New(tElem)
			if vl != nil {
				newVal.Elem().Set(reflect.ValueOf(vl))
			}
			return newVal.Interface(), nil
		}
	case reflect.Struct:
		newVal := reflect.New(t)
		if err = TryCopyStructContext(ctx, newVal.Interface(), v.Interface(), tags...); err == nil {
			return newVal.Elem().Interface(), nil
		}
	default:
		if v.Type() == t {
			return v.Interface(), nil
		}
		if v.Type().ConvertibleTo(t) {
			return v.Convert(t).Interface(), nil
		}
		err = wrapError(ErrUnsupportedType, t.String())
	}
	return nil, err
}

// numberAs converts v into the numeric type R and then into the
// (possibly named) target type t.
func numberAs[R Numeric](v any, t reflect.Type) (any, error) {
	// Overflow is not reported here so that Cast, To, Slice, Map, ...
	// keep converting with wrap-around as before; only TryNumber checks it.
	n, err := number[R](v, false)
	// On error the zero value of the target type is returned with the error
	return asType(n, t), err
}

// asType converts a basic value into the named target type (type MyInt int)
// when its type differs from t.
func asType(val any, t reflect.Type) any {
	if reflect.TypeOf(val) != t {
		return reflect.ValueOf(val).Convert(t).Interface()
	}
	return val
}

// ReflectToType converts a reflection value to a reflection type or returns nil.
func ReflectToType(v reflect.Value, t reflect.Type, tags ...string) any {
	return ReflectToTypeContext(context.Background(), v, t, tags...)
}

// ReflectToTypeContext converts a reflection value to a reflection type or returns nil.
func ReflectToTypeContext(ctx context.Context, v reflect.Value, t reflect.Type, tags ...string) any {
	val, _ := ReflectTryToTypeContext(ctx, v, t, true, tags...)
	return val
}

// TryCastValue source type into the target type
func TryCastValue[R any, T any](v T, recursive bool, tags ...string) (R, error) {
	return TryCastValueContext[R](context.Background(), v, recursive, tags...)
}

// TryCastValueContext source type into the target type
func TryCastValueContext[R any, T any](ctx context.Context, v T, recursive bool, tags ...string) (R, error) {
	if r, ok, err := castBasic[R](any(v)); ok {
		return r, err
	}
	if isAnyType[R]() {
		// A separate boxing site: v escapes here only when R is any.
		if r, ok := castAny[R](any(v)); ok {
			return r, nil
		}
	}
	var (
		rVal     R
		val, err = TryToContext(ctx, v, rVal, tags...)
	)
	if err != nil {
		return rVal, err
	}
	switch nval := val.(type) {
	case *R:
		return *nval, nil
	case nil:
		return rVal, nil
	case R:
		return nval, nil
	default:
		return rVal, wrapError(ErrUnsupportedType, fmt.Sprintf("cannot assert %T to target type", val))
	}
}

// TryCastRecursive source type into the target type with recursive data converting
func TryCastRecursive[R any, T any](v T, tags ...string) (R, error) {
	return TryCastRecursiveContext[R](context.Background(), v, tags...)
}

// TryCastRecursiveContext source type into the target type with recursive data converting
func TryCastRecursiveContext[R any, T any](ctx context.Context, v T, tags ...string) (R, error) {
	return TryCastValueContext[R](ctx, v, true, tags...)
}

// TryCast source type into the target type
func TryCast[R any, T any](v T, tags ...string) (R, error) {
	return TryCastContext[R](context.Background(), v, tags...)
}

// TryCastContext source type into the target type
func TryCastContext[R any, T any](ctx context.Context, v T, tags ...string) (R, error) {
	return TryCastValueContext[R](ctx, v, false, tags...)
}

// Cast source type into the target type
func Cast[R any, T any](v T, tags ...string) R {
	return CastContext[R](context.Background(), v, tags...)
}

// CastContext source type into the target type
func CastContext[R any, T any](ctx context.Context, v T, tags ...string) R {
	val, _ := TryCastContext[R](ctx, v, tags...)
	return val
}

// CastRecursive source type into the target type
func CastRecursive[R any, T any](v T, tags ...string) R {
	return CastRecursiveContext[R](context.Background(), v, tags...)
}

// CastRecursiveContext source type into the target type
func CastRecursiveContext[R any, T any](ctx context.Context, v T, tags ...string) R {
	val, _ := TryCastRecursiveContext[R](ctx, v, tags...)
	return val
}

// castBasic converts builtin scalar values (string, []byte, bool and the
// numeric types) into a builtin scalar R without reflection. It gives the
// same result as the reflection path: on error the zero value is returned.
// ok is false when either side is not a builtin scalar type.
func castBasic[R any](v any) (r R, ok bool, err error) {
	if !isBuiltinScalar(v) {
		return r, false, nil
	}
	switch p := any(&r).(type) {
	case *string:
		*p = builtinStr(v)
	case *bool:
		*p = Bool(v)
	case *int:
		*p, err = number[int](v, false)
	case *int8:
		*p, err = number[int8](v, false)
	case *int16:
		*p, err = number[int16](v, false)
	case *int32:
		*p, err = number[int32](v, false)
	case *int64:
		*p, err = number[int64](v, false)
	case *uint:
		*p, err = number[uint](v, false)
	case *uint8:
		*p, err = number[uint8](v, false)
	case *uint16:
		*p, err = number[uint16](v, false)
	case *uint32:
		*p, err = number[uint32](v, false)
	case *uint64:
		*p, err = number[uint64](v, false)
	case *uintptr:
		*p, err = number[uintptr](v, false)
	case *float32:
		*p, err = number[float32](v, false)
	case *float64:
		*p, err = number[float64](v, false)
	default:
		return r, false, nil
	}
	if err != nil {
		var zero R
		return zero, true, err
	}
	return r, true, nil
}

// builtinStr formats a builtin scalar like TryStr, without making v escape.
func builtinStr(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case int:
		return strconv.FormatInt(int64(val), 10)
	case int8:
		return strconv.FormatInt(int64(val), 10)
	case int16:
		return strconv.FormatInt(int64(val), 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case int64:
		return strconv.FormatInt(val, 10)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uint8:
		return strconv.FormatUint(uint64(val), 10)
	case uint16:
		return strconv.FormatUint(uint64(val), 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	case uintptr:
		return strconv.FormatUint(uint64(val), 10)
	case float32:
		return formatFloat(float64(val), 32)
	case float64:
		return formatFloat(val, 64)
	}
	return ""
}

// isBuiltinScalar reports whether v holds a value of a builtin (unnamed)
// scalar type, which has no methods such as String or CastSet.
func isBuiltinScalar(v any) bool {
	switch v.(type) {
	case nil, string, []byte, bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64, uintptr,
		float32, float64:
		return true
	}
	return false
}

// isAnyType reports whether R is the empty interface type.
func isAnyType[R any]() bool {
	var r R
	_, ok := any(&r).(*any)
	return ok
}

// castAny returns v as R = any when the reflection path would return v
// itself: for every value except structs, maps, slices and arrays (which
// are deep-copied) and *any (which is dereferenced).
func castAny[R any](v any) (r R, ok bool) {
	if v != nil {
		switch reflect.TypeOf(v).Kind() {
		case reflect.Struct, reflect.Map, reflect.Slice, reflect.Array:
			return r, false
		}
		if _, isPtrAny := v.(*any); isPtrAny {
			return r, false
		}
	}
	*any(&r).(*any) = v
	return r, true
}

// isScalarType reports whether R is a builtin scalar type handled by castBasic.
func isScalarType[R any]() bool {
	var r R
	switch any(&r).(type) {
	case *string, *bool,
		*int, *int8, *int16, *int32, *int64,
		*uint, *uint8, *uint16, *uint32, *uint64, *uintptr,
		*float32, *float64:
		return true
	}
	return false
}
