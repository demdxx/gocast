package gocast

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// castViaReflect is the reflection path of TryCastValueContext, used as the
// reference for the castBasic fast path.
func castViaReflect[R any](v any) (R, error) {
	var rVal R
	val, err := TryToContext(context.Background(), v, rVal)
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
	}
	return rVal, fmt.Errorf("cannot assert %T", val)
}

var castFastInputs = []any{
	nil, "", "0", "1", "-1", "12", "12.5", "-12.5", "1e3", "300", "-300", "abc", "true", "FALSE", "t",
	"18446744073709551615", "18446744073709551616", "9223372036854775808", "1e400", "NaN", " 5",
	[]byte("42"), []byte(""), []byte("x"),
	true, false,
	0, 1, -1, 127, 128, 255, 256, 300, -129, math.MaxInt64, math.MinInt64,
	int8(-5), int16(1000), int32(-70000), int64(1) << 40,
	uint(7), uint8(200), uint16(65535), uint32(1) << 31, uint64(math.MaxUint64), uintptr(9),
	float32(1.5), float32(-0.1), float32(3e38), 2.9, -2.9, 1234567.0, 1e21, 1e300, -1e300, 0.1,
	math.NaN(), math.Inf(1), math.Inf(-1),
}

func checkCastFast[R any](t *testing.T) {
	var zero R
	for _, in := range castFastInputs {
		want, wantErr := castViaReflect[R](in)
		got, ok, err := castBasic[R](in)
		name := fmt.Sprintf("%T(%v) -> %T", in, in, zero)
		if !assert.True(t, ok, name) {
			continue
		}
		assert.Equal(t, wantErr != nil, err != nil, "%s: %v / %v", name, wantErr, err)
		if wantErr != nil && err != nil {
			assert.Equal(t, wantErr.Error(), err.Error(), name)
		}
		assert.True(t, sameValue(want, got), "%s: reflect %v, fast %v", name, want, got)

		// and through the public API
		pub, perr := TryCast[R](in)
		assert.Equal(t, err != nil, perr != nil, name)
		assert.True(t, sameValue(got, pub), "%s: TryCast %v, fast %v", name, pub, got)
	}
}

// sameValue compares two values, treating NaN as equal to NaN.
func sameValue(a, b any) bool {
	switch x := a.(type) {
	case float64:
		if y, ok := b.(float64); ok && math.IsNaN(x) {
			return math.IsNaN(y)
		}
	case float32:
		if y, ok := b.(float32); ok && math.IsNaN(float64(x)) {
			return math.IsNaN(float64(y))
		}
	}
	return a == b
}

func TestCastBasicMatchesReflect(t *testing.T) {
	checkCastFast[string](t)
	checkCastFast[bool](t)
	checkCastFast[int](t)
	checkCastFast[int8](t)
	checkCastFast[int16](t)
	checkCastFast[int32](t)
	checkCastFast[int64](t)
	checkCastFast[uint](t)
	checkCastFast[uint8](t)
	checkCastFast[uint16](t)
	checkCastFast[uint32](t)
	checkCastFast[uint64](t)
	checkCastFast[uintptr](t)
	checkCastFast[float32](t)
	checkCastFast[float64](t)
}

type castFastStringer int

func (castFastStringer) String() string { return "stringer" }

func TestCastBasicFallsBack(t *testing.T) {
	// non-builtin sources and targets keep using the reflection path
	for _, in := range []any{castFastStringer(1), regInt(5), Ptr(5), []int{1}, struct{}{}} {
		_, ok, _ := castBasic[string](in)
		assert.False(t, ok, "%T", in)
	}
	_, ok, _ := castBasic[regInt](5)
	assert.False(t, ok)
	for _, in := range []any{struct{ A int }{1}, map[string]int{"a": 1}, []int{1}, [2]int{1, 2}, []byte("x"), new(any)} {
		_, ok = castAny[any](in)
		assert.False(t, ok, "%T", in)
	}

	assert.Equal(t, "stringer", Cast[string](castFastStringer(1)))
	assert.Equal(t, regInt(7), Cast[regInt]("7"))
	assert.Equal(t, "5", Cast[string](Ptr(5)))
}

func BenchmarkTryCastBasic(b *testing.B) {
	b.Run("int_to_string", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryCast[string](12345)
		}
	})
	b.Run("string_to_int", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryCast[int]("12345")
		}
	})
	b.Run("any_to_float64", func(b *testing.B) {
		var v any = 12
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryCast[float64](v)
		}
	})
	b.Run("slice_int_to_string", func(b *testing.B) {
		src := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TrySlice[string](src)
		}
	})
	b.Run("map_any_to_string", func(b *testing.B) {
		src := map[string]any{"a": 1, "b": "x", "c": 2.5, "d": true}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryMap[string, string](src)
		}
	})
}

func TestCastBasicAnyMatchesReflect(t *testing.T) {
	var (
		n           = 5
		anyVal  any = 7
		nilPtr  *int
		stringV = castFastStringer(3)
	)
	inputs := append([]any{}, castFastInputs...)
	inputs = append(inputs, &n, &anyVal, nilPtr, stringV, regInt(4), regStr("s"), time.Second,
		errors.New("e"), make(chan int), struct{ A int }{1}, map[string]int{"a": 1}, []int{1}, [2]int{1, 2})
	for _, in := range inputs {
		want, wantErr := castViaReflect[any](in)
		got, err := TryCast[any](in)
		name := fmt.Sprintf("%T(%v)", in, in)
		assert.Equal(t, wantErr, err, name)
		if f, ok := want.(float64); ok && math.IsNaN(f) {
			assert.True(t, math.IsNaN(got.(float64)), name)
			continue
		}
		assert.Equal(t, want, got, name)
		if _, isFast := castAny[any](in); isFast {
			assert.True(t, sameValue(in, got) || in == nil, "fast path must return the input: %s", name)
		}
	}
}
