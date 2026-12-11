package gocast

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"testing"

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
		if f, isF := any(want).(float64); isF && math.IsNaN(f) {
			assert.True(t, math.IsNaN(any(got).(float64)), name)
			continue
		}
		if f, isF := any(want).(float32); isF && math.IsNaN(float64(f)) {
			assert.True(t, math.IsNaN(float64(any(got).(float32))), name)
			continue
		}
		assert.Equal(t, want, got, name)

		// and through the public API
		pub, perr := TryCast[R](in)
		assert.Equal(t, err != nil, perr != nil, name)
		if !reflect.ValueOf(&pub).Elem().Equal(reflect.ValueOf(&got).Elem()) {
			if f, isF := any(got).(float64); !isF || !math.IsNaN(f) {
				if f32, isF32 := any(got).(float32); !isF32 || !math.IsNaN(float64(f32)) {
					t.Errorf("%s: TryCast = %v, castBasic = %v", name, pub, got)
				}
			}
		}
	}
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
	_, ok, _ = castBasic[any](5)
	assert.False(t, ok)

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
