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

// TryNumber converts from types which could be numbers.
// Integer and float sources that do not fit into R are converted as by
// Number and reported with an error wrapping strconv.ErrRange. Float
// sources are truncated towards zero without an error.
func TryNumber[R Numeric](v any) (R, error) {
	return number[R](v, true)
}

// number converts v into R. With strict set, values that do not fit into R
// are reported with strconv.ErrRange; the result is the same either way.
func number[R Numeric](v any, strict bool) (R, error) {
	switch v := v.(type) {
	case nil:
		return R(0), nil
	case R:
		return v, nil
	case *R:
		if v == nil {
			return R(0), nil
		}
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
		r := R(v)
		if strict {
			return r, checkInt(r, int64(v))
		}
		return r, nil
	case int8:
		r := R(v)
		if strict {
			return r, checkInt(r, int64(v))
		}
		return r, nil
	case int16:
		r := R(v)
		if strict {
			return r, checkInt(r, int64(v))
		}
		return r, nil
	case int32:
		r := R(v)
		if strict {
			return r, checkInt(r, int64(v))
		}
		return r, nil
	case int64:
		r := R(v)
		if strict {
			return r, checkInt(r, v)
		}
		return r, nil
	case uint:
		r := R(v)
		if strict {
			return r, checkUint(r, uint64(v))
		}
		return r, nil
	case uint8:
		r := R(v)
		if strict {
			return r, checkUint(r, uint64(v))
		}
		return r, nil
	case uint16:
		r := R(v)
		if strict {
			return r, checkUint(r, uint64(v))
		}
		return r, nil
	case uint32:
		r := R(v)
		if strict {
			return r, checkUint(r, uint64(v))
		}
		return r, nil
	case uintptr:
		r := R(v)
		if strict {
			return r, checkUint(r, uint64(v))
		}
		return r, nil
	case uint64:
		r := R(v)
		if strict {
			return r, checkUint(r, v)
		}
		return r, nil
	case float32:
		return fromFloat[R](float64(v), strict)
	case float64:
		return fromFloat[R](v, strict)
	}
	return namedNumber[R](v, strict)
}

// checkInt reports an error when r = R(v) did not keep the value of v.
func checkInt[R Numeric](r R, v int64) error {
	if isIntType[R]() && (int64(r) != v || (r < 0) != (v < 0)) {
		return rangeError("TryNumber", strconv.FormatInt(v, 10))
	}
	return nil
}

// checkUint reports an error when r = R(v) did not keep the value of v.
func checkUint[R Numeric](r R, v uint64) error {
	if isIntType[R]() && (r < 0 || uint64(r) != v) {
		return rangeError("TryNumber", strconv.FormatUint(v, 10))
	}
	return nil
}

// fromFloat converts v into R, reporting values outside of the range of R
// (and NaN for integers) when strict. The fraction is dropped silently.
func fromFloat[R Numeric](v float64, strict bool) (R, error) {
	r := R(v)
	if strict {
		isFloat, signed, bits := numericKind[R]()
		var ok bool
		if isFloat {
			ok = bits == 64 || math.IsInf(v, 0) || math.IsNaN(v) || !math.IsInf(float64(r), 0)
		} else {
			ok = floatFitsInt(v, signed, bits)
		}
		if !ok {
			return r, rangeError("TryNumber", strconv.FormatFloat(v, 'g', -1, 64))
		}
	}
	return r, nil
}

// floatFitsInt reports whether the integer part of f fits into an integer
// type of the given signedness and size. NaN never fits.
func floatFitsInt(f float64, signed bool, bits int) bool {
	minV, maxV := -1., math.Ldexp(1, bits)
	if signed {
		minV, maxV = -math.Ldexp(1, bits-1)-1, math.Ldexp(1, bits-1)
	}
	return f > minV && f < maxV
}

// namedNumber converts named types (type MyInt int, type MyStr string, ...)
// and pointers to them. It reads the value directly from the interface
// instead of calling reflect.ValueOf, which would make v escape and force
// every caller of Int/Number/... to heap-allocate the interface box.
func namedNumber[R Numeric](v any, strict bool) (R, error) {
	t := reflect.TypeOf(v)
	if t == nil {
		return R(0), nil
	}
	// An interface is a (type, data) pair. Pointers are stored directly in the
	// data word; every other kind handled below is stored behind it.
	data := (*[2]unsafe.Pointer)(unsafe.Pointer(&v))[1]
	if t.Kind() == reflect.Pointer {
		return numberAt[R](t.Elem(), data, strict)
	}
	return numberAt[R](t, data, strict)
}

// numberAt converts the value of type t stored at p into R.
func numberAt[R Numeric](t reflect.Type, p unsafe.Pointer, strict bool) (R, error) {
	if p == nil {
		return R(0), nil
	}
	switch t.Kind() {
	case reflect.Int:
		return fromInt[R](int64(*(*int)(p)), strict)
	case reflect.Int8:
		return fromInt[R](int64(*(*int8)(p)), strict)
	case reflect.Int16:
		return fromInt[R](int64(*(*int16)(p)), strict)
	case reflect.Int32:
		return fromInt[R](int64(*(*int32)(p)), strict)
	case reflect.Int64:
		return fromInt[R](*(*int64)(p), strict)
	case reflect.Uint:
		return fromUint[R](uint64(*(*uint)(p)), strict)
	case reflect.Uint8:
		return fromUint[R](uint64(*(*uint8)(p)), strict)
	case reflect.Uint16:
		return fromUint[R](uint64(*(*uint16)(p)), strict)
	case reflect.Uint32:
		return fromUint[R](uint64(*(*uint32)(p)), strict)
	case reflect.Uint64:
		return fromUint[R](*(*uint64)(p), strict)
	case reflect.Uintptr:
		return fromUint[R](uint64(*(*uintptr)(p)), strict)
	case reflect.Float32:
		return fromFloat[R](float64(*(*float32)(p)), strict)
	case reflect.Float64:
		return fromFloat[R](*(*float64)(p), strict)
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
		return numberAt[R](t.Elem(), *(*unsafe.Pointer)(p), strict)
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
		if !floatFitsInt(f, signed, bits) {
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
	res, _ := number[R](v, false)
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

// isIntType reports whether R is an integer type.
func isIntType[R Numeric]() bool {
	half := 0.5
	return R(half) == 0
}

// fromInt converts v into R, reporting overflow when strict.
func fromInt[R Numeric](v int64, strict bool) (R, error) {
	r := R(v)
	if strict {
		return r, checkInt(r, v)
	}
	return r, nil
}

// fromUint converts v into R, reporting overflow when strict.
func fromUint[R Numeric](v uint64, strict bool) (R, error) {
	r := R(v)
	if strict {
		return r, checkUint(r, v)
	}
	return r, nil
}
