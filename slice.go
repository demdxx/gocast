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
	"reflect"
)

// TrySlice converts one type of array to other or returns error
func TrySlice[R any, S any](src []S, tags ...string) (res []R, err error) {
	return TrySliceContext[R](context.Background(), src, tags...)
}

// TrySliceContext converts one type of array to other or returns error
func TrySliceContext[R any, S any](ctx context.Context, src []S, tags ...string) (res []R, err error) {
	res = make([]R, len(src))
	switch srcArr := any(src).(type) {
	case []R:
		copy(res, srcArr)
	default:
		for i, v := range src {
			var newVal R
			if newVal, err = TryCastContext[R](ctx, v, tags...); err != nil {
				return nil, err
			} else {
				res[i] = newVal
			}
		}
	}
	return res, nil
}

// Slice converts one type of array to other or returns nil if not compatible
func Slice[R any, S any](src []S, tags ...string) []R {
	return SliceContext[R](context.Background(), src, tags...)
}

// SliceContext converts one type of array to other or returns nil if not compatible
func SliceContext[R any, S any](ctx context.Context, src []S, tags ...string) []R {
	res, _ := TrySliceContext[R](ctx, src, tags...)
	return res
}

// TryAnySlice converts any input slice into destination type slice as return value
func TryAnySlice[R any](src any, tags ...string) (res []R, err error) {
	return TryAnySliceContext[R](context.Background(), src, tags...)
}

// TryAnySliceContext converts any input slice into destination type slice as return value
func TryAnySliceContext[R any](ctx context.Context, src any, tags ...string) ([]R, error) {
	if res, ok, err := anySliceFast[R](ctx, src, tags); ok {
		return res, err
	}
	res := []R{}
	err := TryToAnySliceContext(ctx, &res, src, tags...)
	return res, err
}

// AnySlice converts any input slice into destination type slice as return value
func AnySlice[R any](src any, tags ...string) []R {
	return AnySliceContext[R](context.Background(), src, tags...)
}

// AnySliceContext converts any input slice into destination type slice as return value
func AnySliceContext[R any](ctx context.Context, src any, tags ...string) []R {
	res, _ := TryAnySliceContext[R](ctx, src, tags...)
	return res
}

// TryToAnySlice converts any input slice into destination type slice
func TryToAnySlice(dst, src any, tags ...string) error {
	return TryToAnySliceContext(context.Background(), dst, src, tags...)
}

// TryToAnySliceContext converts any input slice into destination type slice
func TryToAnySliceContext(ctx context.Context, dst, src any, tags ...string) error {
	if dst == nil || src == nil {
		if dst == nil {
			return wrapError(ErrInvalidParams, "TryToAnySliceContext `destination` parameter is nil")
		}
		return wrapError(ErrInvalidParams, "TryToAnySliceContext `source` parameter is nil")
	}

	dstSlice := reflectTarget(reflect.ValueOf(dst))
	if k := dstSlice.Kind(); k != reflect.Slice && k != reflect.Array {
		return wrapError(ErrInvalidParams, "TryToAnySliceContext `destination` parameter is not a slice or array")
	}

	srcSlice := reflectTarget(reflect.ValueOf(src))
	if k := srcSlice.Kind(); k != reflect.Slice && k != reflect.Array {
		return wrapError(ErrInvalidParams, "TryToAnySliceContext `source` parameter is not a slice or array")
	}

	dstElemType := dstSlice.Type().Elem()

	if dstSlice.Len() < srcSlice.Len() {
		if dstSlice.Kind() == reflect.Array {
			return wrapError(ErrInvalidParams, "TryToAnySliceContext `destination` array is shorter than `source`")
		}
		if !dstSlice.CanSet() {
			return wrapError(ErrInvalidParams, "TryToAnySliceContext `destination` slice is not settable, pass a pointer to it")
		}
		newv := reflect.MakeSlice(dstSlice.Type(), srcSlice.Len(), srcSlice.Len())
		reflect.Copy(newv, dstSlice)
		dstSlice.Set(newv)
		dstSlice.SetLen(srcSlice.Len())
	}

	for i := 0; i < srcSlice.Len(); i++ {
		if err := setSliceItem(ctx, dstSlice.Index(i), srcSlice.Index(i), dstElemType, tags); err != nil {
			return err
		}
	}

	return nil
}

// setSliceItem converts one source element into the destination element.
func setSliceItem(ctx context.Context, dstItem, srcItem reflect.Value, dstElemType reflect.Type, tags []string) error {
	if setter, _ := dstItem.Interface().(CastSetter); setter != nil {
		if dstItem.Kind() == reflect.Pointer && dstItem.IsNil() {
			dstItem.Set(reflect.New(dstItem.Type().Elem()))
			setter, _ = dstItem.Interface().(CastSetter)
		}
		return setter.CastSet(ctx, srcItem.Interface())
	} else if dstItem.CanAddr() {
		if setter, _ := dstItem.Addr().Interface().(CastSetter); setter != nil {
			return setter.CastSet(ctx, srcItem.Interface())
		}
	}
	v, err := ReflectTryToTypeContext(ctx, srcItem, dstElemType, true, tags...)
	if err != nil {
		return err
	}
	if v == nil {
		dstItem.Set(reflect.Zero(dstElemType))
	} else {
		dstItem.Set(reflect.ValueOf(v))
	}
	return nil
}

// anySliceFast converts slices of any or of builtin scalars into slices of
// builtin scalars or of any without reflecting over every element. Elements
// it cannot convert directly go through setSliceItem, so the result is the
// same as with TryToAnySliceContext, including the partially filled slice
// on error. ok is false when the fast path does not apply.
func anySliceFast[R any](ctx context.Context, src any, tags []string) ([]R, bool, error) {
	switch {
	case isAnyType[R]():
		switch s := src.(type) {
		case []any:
			return fillAnySlice[R](ctx, s, tags)
		}
	case isScalarType[R]():
		switch s := src.(type) {
		case []any:
			return fillScalarSlice[R](ctx, s, tags)
		case []string:
			return fillScalarSlice[R](ctx, s, tags)
		case []int:
			return fillScalarSlice[R](ctx, s, tags)
		case []int64:
			return fillScalarSlice[R](ctx, s, tags)
		case []int32:
			return fillScalarSlice[R](ctx, s, tags)
		case []uint:
			return fillScalarSlice[R](ctx, s, tags)
		case []uint64:
			return fillScalarSlice[R](ctx, s, tags)
		case []uint32:
			return fillScalarSlice[R](ctx, s, tags)
		case []float64:
			return fillScalarSlice[R](ctx, s, tags)
		case []float32:
			return fillScalarSlice[R](ctx, s, tags)
		case []bool:
			return fillScalarSlice[R](ctx, s, tags)
		}
	}
	return nil, false, nil
}

// fillScalarSlice converts the elements of s into the builtin scalar R.
func fillScalarSlice[R, S any](ctx context.Context, s []S, tags []string) ([]R, bool, error) {
	res := make([]R, len(s))
	var dstV, srcV reflect.Value
	for i := range s {
		r, ok, err := castBasic[R](any(s[i]))
		if ok {
			if err != nil {
				return res, true, err
			}
			res[i] = r
			continue
		}
		if !dstV.IsValid() {
			dstV, srcV = reflect.ValueOf(res), reflect.ValueOf(s)
		}
		if err := setSliceItem(ctx, dstV.Index(i), srcV.Index(i), dstV.Type().Elem(), tags); err != nil {
			return res, true, err
		}
	}
	return res, true, nil
}

// fillAnySlice copies the elements of s into []any (R is any). Like the
// reflection path it keeps every value except pointers, which go through
// setSliceItem (they are dereferenced there).
func fillAnySlice[R any](ctx context.Context, s []any, tags []string) ([]R, bool, error) {
	res := make([]R, len(s))
	var dstV, srcV reflect.Value
	for i, v := range s {
		if v == nil || reflect.TypeOf(v).Kind() != reflect.Pointer {
			*any(&res[i]).(*any) = v
			continue
		}
		if !dstV.IsValid() {
			dstV, srcV = reflect.ValueOf(res), reflect.ValueOf(s)
		}
		if err := setSliceItem(ctx, dstV.Index(i), srcV.Index(i), dstV.Type().Elem(), tags); err != nil {
			return res, true, err
		}
	}
	return res, true, nil
}

// IsSlice returns true if v is a slice or array
func IsSlice(v any) bool {
	switch v.(type) {
	// Check default types first for performance
	case []any, []string, []bool,
		[]int, []int8, []int16, []int32, []int64,
		[]uint, []uint8, []uint16, []uint32, []uint64,
		[]float32, []float64:
		return true
	default:
		refValue := reflect.ValueOf(v)
		kind := refValue.Kind()
		return kind == reflect.Slice || kind == reflect.Array
	}
}
