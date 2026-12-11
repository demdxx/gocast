package gocast

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type rangeInt8 int8

func TestTryNumberRange(t *testing.T) {
	type check func() (any, error)
	overflow := map[string]check{
		"int_to_int8":         func() (any, error) { return TryNumber[int8](300) },
		"neg_to_uint":         func() (any, error) { return TryNumber[uint](-1) },
		"neg_int8_to_uint8":   func() (any, error) { return TryNumber[uint8](int8(-1)) },
		"uint64_to_int64":     func() (any, error) { return TryNumber[int64](uint64(math.MaxUint64)) },
		"uint_to_int8":        func() (any, error) { return TryNumber[int8](uint(200)) },
		"float_to_int8":       func() (any, error) { return TryNumber[int8](128.0) },
		"float_to_uint":       func() (any, error) { return TryNumber[uint](-1.0) },
		"nan_to_int":          func() (any, error) { return TryNumber[int](math.NaN()) },
		"inf_to_int64":        func() (any, error) { return TryNumber[int64](math.Inf(1)) },
		"float64_to_float32":  func() (any, error) { return TryNumber[float32](1e300) },
		"named_int_to_int8":   func() (any, error) { return TryNumber[int8](regInt(300)) },
		"ptr_int_to_int8":     func() (any, error) { return TryNumber[int8](Ptr(300)) },
		"int_to_named_int8":   func() (any, error) { return TryNumber[rangeInt8](1000) },
		"named_float_to_uint": func() (any, error) { return TryNumber[uint8](regFloat(256)) },
	}
	for name, fn := range overflow {
		_, err := fn()
		assert.ErrorIs(t, err, strconv.ErrRange, name)
		var numErr *strconv.NumError
		assert.True(t, errors.As(err, &numErr), name)
	}

	fits := map[string]check{
		"int_to_int8":     func() (any, error) { return TryNumber[int8](-128) },
		"uint_to_uint8":   func() (any, error) { return TryNumber[uint8](uint(255)) },
		"int64_to_uint64": func() (any, error) { return TryNumber[uint64](int64(math.MaxInt64)) },
		"truncate":        func() (any, error) { return TryNumber[int8](127.9) },
		"neg_fraction":    func() (any, error) { return TryNumber[uint](-0.5) },
		"int_to_float32":  func() (any, error) { return TryNumber[float32](math.MaxInt64) },
		"inf_to_float32":  func() (any, error) { return TryNumber[float32](math.Inf(-1)) },
		"nan_to_float64":  func() (any, error) { return TryNumber[float64](math.NaN()) },
		"max_float32":     func() (any, error) { return TryNumber[float32](float64(math.MaxFloat32)) },
	}
	for name, fn := range fits {
		_, err := fn()
		assert.NoError(t, err, name)
	}

	// the value is the same as without the check
	v, err := TryNumber[int8](300)
	assert.Error(t, err)
	assert.Equal(t, Number[int8](300), v)
}

// Functions without Try keep wrapping around silently.
func TestNumberOverflowUnchanged(t *testing.T) {
	assert.Equal(t, int8(44), Number[int8](300))
	assert.Equal(t, uint(math.MaxUint), Uint(-1))
	assert.Equal(t, int8(44), Int8(300))
	assert.Equal(t, int8(44), Cast[int8](300))
	assert.Equal(t, []int8{44}, Slice[int8]([]int{300}))
	assert.Equal(t, int8(44), To(300, int8(0)))
	v, err := TryCast[int8](300)
	assert.NoError(t, err, "TryCast keeps the previous behavior")
	assert.Equal(t, int8(44), v)
}

func TestStrFloatFormat(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{1234567.0, "1234567"},
		{100.0, "100"},
		{-0.5, "-0.5"},
		{0.0, "0"},
		{1e20, "100000000000000000000"},
		{1e21, "1e+21"},
		{1.5e-7, "1.5e-7"},
		{0.000001, "0.000001"},
		{123456789.125, "123456789.125"},
		{float32(0.1), "0.1"},
		{float32(16777216), "16777216"},
		{float32(1e-7), "1e-7"},
		{math.Inf(1), "+Inf"},
		{math.NaN(), "NaN"},
		{regFloat(2.5e6), "2500000"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Str(tt.in), "%v", tt.in)
	}
	assert.Equal(t, "1234567", ReflectStr(reflect.ValueOf(1234567.0)))
	assert.Equal(t, "0.1", ReflectStr(reflect.ValueOf(float32(0.1))))
	// round trip
	for _, f := range []float64{1.0 / 3, 1e-300, 9007199254740993, 5e-324} {
		back, err := strconv.ParseFloat(Str(f), 64)
		require.NoError(t, err)
		assert.Equal(t, f, back)
	}
}

func TestTimeFromNumbers(t *testing.T) {
	type target struct {
		At time.Time `json:"at"`
	}
	want := time.Unix(1700000000, 0)
	for _, v := range []any{
		int(1700000000), int32(1700000000), int64(1700000000),
		uint(1700000000), uint32(1700000000), uint64(1700000000),
		float64(1700000000), json.Number("1700000000"),
	} {
		var dst target
		require.NoError(t, TryCopyStruct(&dst, map[string]any{"at": v}, "json"), "%T", v)
		assert.True(t, want.Equal(dst.At), "%T: %v", v, dst.At)
	}

	var dst target
	require.NoError(t, TryCopyStruct(&dst, map[string]any{"at": 1700000000.25}, "json"))
	assert.True(t, time.Unix(1700000000, 250000000).Equal(dst.At), dst.At)
	require.NoError(t, TryCopyStruct(&dst, map[string]any{"at": json.Number("1.5")}, "json"))
	assert.True(t, time.Unix(1, 500000000).Equal(dst.At), dst.At)

	assert.Error(t, TryCopyStruct(&dst, map[string]any{"at": math.NaN()}, "json"))
	assert.Error(t, TryCopyStruct(&dst, map[string]any{"at": json.Number("x")}, "json"))
	assert.ErrorIs(t, TryCopyStruct(&dst, map[string]any{"at": []int{1}}, "json"), ErrUnsupportedType)

	tm, err := TryCast[time.Time](int64(1700000000))
	require.NoError(t, err)
	assert.True(t, want.Equal(tm))
}

type stringerFloat float64

func (f stringerFloat) String() string { return "custom" }

func TestStrNamedFloatStringer(t *testing.T) {
	assert.Equal(t, "custom", Str(stringerFloat(1e6)))
	assert.Equal(t, "1s", Str(time.Second))
}
