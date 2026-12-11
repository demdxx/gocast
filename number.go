package gocast

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"unsafe"
)

// Numeric is the constraint satisfied by all integer and floating-point types.
// It replaces the former dependency on golang.org/x/exp/constraints.
type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// TryNumber converts from types which could be numbers
func TryNumber[R Numeric](v any) (R, error) {
	switch v := v.(type) {
	case nil:
		return R(0), nil
	case R:
		return v, nil
	case *R:
		return *v, nil
	}
	switch v := v.(type) {
	case string:
		return parseNumber[R](v)
	case []byte:
		return parseNumber[R](string(v))
	case bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case int:
		return R(v), nil
	case int8:
		return R(v), nil
	case int16:
		return R(v), nil
	case int32:
		return R(v), nil
	case int64:
		return R(v), nil
	case uint:
		return R(v), nil
	case uint8:
		return R(v), nil
	case uint16:
		return R(v), nil
	case uint32:
		return R(v), nil
	case uintptr:
		return R(v), nil
	case uint64:
		return R(v), nil
	case float32:
		return R(v), nil
	case float64:
		return R(v), nil
	}
	return namedNumber[R](v)
}

// namedNumber converts named types (type MyInt int, type MyStr string, ...)
// and pointers to them. It reads the value directly from the interface
// instead of calling reflect.ValueOf, which would make v escape and force
// every caller of Int/Number/... to heap-allocate the interface box.
func namedNumber[R Numeric](v any) (R, error) {
	t := reflect.TypeOf(v)
	if t == nil {
		return R(0), nil
	}
	// An interface is a (type, data) pair. Pointers are stored directly in the
	// data word; every other kind handled below is stored behind it.
	data := (*[2]unsafe.Pointer)(unsafe.Pointer(&v))[1]
	if t.Kind() == reflect.Pointer {
		return numberAt[R](t.Elem(), data)
	}
	return numberAt[R](t, data)
}

// numberAt converts the value of type t stored at p into R.
func numberAt[R Numeric](t reflect.Type, p unsafe.Pointer) (R, error) {
	if p == nil {
		return R(0), nil
	}
	switch t.Kind() {
	case reflect.Int:
		return R(*(*int)(p)), nil
	case reflect.Int8:
		return R(*(*int8)(p)), nil
	case reflect.Int16:
		return R(*(*int16)(p)), nil
	case reflect.Int32:
		return R(*(*int32)(p)), nil
	case reflect.Int64:
		return R(*(*int64)(p)), nil
	case reflect.Uint:
		return R(*(*uint)(p)), nil
	case reflect.Uint8:
		return R(*(*uint8)(p)), nil
	case reflect.Uint16:
		return R(*(*uint16)(p)), nil
	case reflect.Uint32:
		return R(*(*uint32)(p)), nil
	case reflect.Uint64:
		return R(*(*uint64)(p)), nil
	case reflect.Uintptr:
		return R(*(*uintptr)(p)), nil
	case reflect.Float32:
		return R(*(*float32)(p)), nil
	case reflect.Float64:
		return R(*(*float64)(p)), nil
	case reflect.Bool:
		if *(*bool)(p) {
			return 1, nil
		}
		return 0, nil
	case reflect.String:
		return parseNumber[R](*(*string)(p))
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return parseNumber[R](string(*(*[]byte)(p)))
		}
	case reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			return parseNumber[R](string(unsafe.Slice((*byte)(p), t.Len())))
		}
	case reflect.Pointer:
		return numberAt[R](t.Elem(), *(*unsafe.Pointer)(p))
	}
	return R(0), ErrUnsupportedNumericType
}

// reflectNumber converts named types (type MyInt int, type MyStr string, ...)
// and pointers to them through reflection.
func reflectNumber[R Numeric](v reflect.Value) (R, error) {
	v = reflectTarget(v)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return R(v.Int()), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return R(v.Uint()), nil
	case reflect.Float32, reflect.Float64:
		return R(v.Float()), nil
	case reflect.Bool:
		if v.Bool() {
			return 1, nil
		}
		return 0, nil
	case reflect.String:
		return parseNumber[R](v.String())
	case reflect.Slice, reflect.Array:
		if b, ok := reflectBytes(v); ok {
			return parseNumber[R](string(b))
		}
	case reflect.Invalid:
		return R(0), nil
	}
	return R(0), ErrUnsupportedNumericType
}

// isFloatStr reports whether the numeric string should be parsed as a float.
func isFloatStr(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c == '.' || c == 'e' || c == 'E' {
			return true
		}
	}
	return false
}

// numericKind describes R without reflection: whether it is a float,
// whether it is signed and its size in bits.
func numericKind[R Numeric]() (isFloat, signed bool, bits int) {
	var (
		zero R
		half = 0.5
	)
	return R(half) != 0, zero-1 < zero, int(unsafe.Sizeof(zero)) * 8
}

// parseNumber parses a decimal string into R, honoring the bit size and
// signedness of R and reporting strconv.ErrRange on overflow.
func parseNumber[R Numeric](s string) (R, error) {
	isFloat, signed, bits := numericKind[R]()
	switch {
	case isFloat:
		f, err := strconv.ParseFloat(s, bits)
		return R(f), err
	case isFloatStr(s):
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, err
		}
		minV, maxV := -1., math.Ldexp(1, bits)
		if signed {
			minV, maxV = -math.Ldexp(1, bits-1)-1, math.Ldexp(1, bits-1)
		}
		if f <= minV || f >= maxV {
			return 0, rangeError("ParseFloat", s)
		}
		return R(f), nil
	case signed:
		i, err := strconv.ParseInt(s, 10, bits)
		return R(i), err
	default:
		u, err := strconv.ParseUint(s, 10, bits)
		return R(u), err
	}
}

func rangeError(fn, s string) error {
	// clone so that s (often a converted []byte) does not escape to the heap
	return &strconv.NumError{Func: fn, Num: strings.Clone(s), Err: strconv.ErrRange}
}

// reflectBytes returns the content of a byte slice or byte array value,
// including named types (type B []byte) and unaddressable arrays.
func reflectBytes(v reflect.Value) ([]byte, bool) {
	if v.Type().Elem().Kind() != reflect.Uint8 {
		return nil, false
	}
	if v.Kind() == reflect.Slice {
		return v.Bytes(), true
	}
	if v.CanAddr() {
		return v.Slice(0, v.Len()).Bytes(), true
	}
	b := make([]byte, v.Len())
	reflect.Copy(reflect.ValueOf(b), v)
	return b, true
}

// Number converts from types which could be numbers or returns 0
func Number[R Numeric](v any) R {
	res, _ := TryNumber[R](v)
	return res
}

// IsNumeric returns true if input is a numeric
func IsNumericStr(s string) bool {
	if len(s) > 0 && (s[0] == '-' || s[0] == '+') {
		s = s[1:]
	}
	if len(s) == 0 || s[0] == '-' || s[0] == '+' {
		return false
	}
	switch {
	case strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X"):
		return IsStrContainsOf(s[2:], "0123456789abcdefABCDEF")
	case strings.HasPrefix(s, "0o") || strings.HasPrefix(s, "0O") || (s[0] == '0' && len(s) > 1 && s[1] >= '0' && s[1] <= '7'):
		return IsStrContainsOf(s[2:], "01234567")
	case strings.HasPrefix(s, "0b") || strings.HasPrefix(s, "0B"):
		return IsStrContainsOf(s[2:], "01")
	}
	return IsNumeric10Str(s)
}

// IsNumeric10Str returns true if input string is a numeric in base 10
func IsNumeric10Str(s string) bool {
	dot := false
	eSymbol := -1
	isStart := false
	for i, c := range s {
		if c < '0' || c > '9' {
			if c == '.' && !dot && eSymbol == -1 {
				dot = true
				continue
			}
			if i == 0 && (c == '-' || c == '+') {
				continue
			}
			if (c == 'e' || c == 'E') && isStart && eSymbol == -1 {
				eSymbol = i
				continue
			}
			if eSymbol != -1 && (c == '-' || c == '+') && eSymbol == i-1 {
				continue
			}
			return false
		} else {
			isStart = true
		}
	}
	return isStart && eSymbol != len(s)-1
}

// IsNumericOnlyStr returns true if input string is a numeric only
func IsNumericOnlyStr(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
