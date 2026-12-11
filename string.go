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
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// TryReflectStr converts reflection value to string
func TryReflectStr(v reflect.Value) (string, error) {
	if !v.IsValid() {
		return ``, nil
	}
	switch v.Kind() {
	case reflect.String:
		return v.String(), nil
	case reflect.Slice, reflect.Array:
		if b, ok := reflectBytes(v); ok {
			return string(b), nil
		}
	case reflect.Bool:
		if v.Bool() {
			return "true", nil
		}
		return "false", nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10), nil
	case reflect.Float32, reflect.Float64:
		return formatFloat(v.Float(), v.Type().Bits()), nil
	}
	return fmt.Sprintf("%v", v.Interface()), nil
}

// ReflectStr converts reflection value to string
func ReflectStr(v reflect.Value) string {
	s, _ := TryReflectStr(v)
	return s
}

// TryStr from any type
func TryStr(v any) (string, error) {
	switch val := v.(type) {
	case nil:
		return ``, nil
	case string:
		return val, nil
	case []byte:
		return string(val), nil
	case bool:
		if val {
			return "true", nil
		}
		return "false", nil
	case int:
		return strconv.FormatInt(int64(val), 10), nil
	case int8:
		return strconv.FormatInt(int64(val), 10), nil
	case int16:
		return strconv.FormatInt(int64(val), 10), nil
	case int32:
		return strconv.FormatInt(int64(val), 10), nil
	case int64:
		return strconv.FormatInt(val, 10), nil
	case uint:
		return strconv.FormatUint(uint64(val), 10), nil
	case uint8:
		return strconv.FormatUint(uint64(val), 10), nil
	case uint16:
		return strconv.FormatUint(uint64(val), 10), nil
	case uint32:
		return strconv.FormatUint(uint64(val), 10), nil
	case uint64:
		return strconv.FormatUint(val, 10), nil
	case float32:
		return formatFloat(float64(val), 32), nil
	case float64:
		return formatFloat(val, 64), nil
	case reflect.Value:
		return TryReflectStr(reflectTarget(val))
	}
	val := reflectTarget(reflect.ValueOf(v))
	switch val.Kind() {
	case reflect.Float32, reflect.Float64:
		// Named floats (type Price float64) are formatted like float64,
		// unless they define their own text form.
		switch val.Interface().(type) {
		case fmt.Stringer, error, fmt.Formatter:
		default:
			return formatFloat(val.Float(), val.Type().Bits()), nil
		}
	}
	return fmt.Sprintf("%v", val.Interface()), nil
}

// Str returns string value from any type
func Str(v any) string {
	s, _ := TryStr(v)
	return s
}

// IsStr returns true if value is string
func IsStr(v any) bool {
	if v == nil {
		return false
	}
	_, ok := v.(string)
	return ok
}

// IsStrContainsOf returns true if input string contains only chars from subset
func IsStrContainsOf(s, subset string) bool {
	if len(s) == 0 {
		return false
	}
	for _, c := range s {
		if !strings.ContainsRune(subset, c) {
			return false
		}
	}
	return true
}

// formatFloat formats f with the shortest representation that round-trips,
// like encoding/json: plain decimal notation, and exponent notation only for
// very small (< 1e-6) or very large (>= 1e21) magnitudes.
func formatFloat(f float64, bits int) string {
	abs := math.Abs(f)
	if bits == 32 {
		abs = float64(float32(abs))
	}
	if abs == 0 || math.IsInf(abs, 0) || math.IsNaN(abs) || (abs >= 1e-6 && abs < 1e21) {
		return strconv.FormatFloat(f, 'f', -1, bits)
	}
	s := strconv.FormatFloat(f, 'e', -1, bits)
	// clean up e-09 to e-9
	if n := len(s); n >= 4 && s[n-4] == 'e' && s[n-3] == '-' && s[n-2] == '0' {
		s = s[:n-2] + s[n-1:]
	}
	return s
}
