package gocast

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	regInt   int
	regUint8 uint8
	regFloat float64
	regStr   string
	regBytes []byte
	regBool  bool
)

func TestRegressionNamedTypesNumber(t *testing.T) {
	assert.Equal(t, 5, Int(regInt(5)))
	assert.Equal(t, int64(7), Int64(regUint8(7)))
	assert.Equal(t, 1.5, Float64(regFloat(1.5)))
	assert.Equal(t, 5, Int(regStr("5")))
	assert.Equal(t, 12, Int(regBytes("12")))
	assert.Equal(t, 1, Int(regBool(true)))
	assert.Equal(t, 9, Int(Ptr(regInt(9))))
	assert.Equal(t, int64(3), Int64(Ptr(3))) // pointer to a different numeric type
	assert.Equal(t, 0, Int((*regInt)(nil)))
	assert.Equal(t, 12, Int([2]byte{'1', '2'}))
	assert.Equal(t, 4, Int(Ptr(Ptr(regInt(4)))))
	assert.Equal(t, 6, Int(Ptr(regStr("6"))))
	assert.Equal(t, 2.5, Float64(regStr("2.5")))
	assert.Equal(t, uint16(65535), Uint16(regInt(65535)))
	_, err0 := TryNumber[int](Ptr(struct{}{}))
	assert.ErrorIs(t, err0, ErrUnsupportedNumericType)

	_, err := TryNumber[int](struct{}{})
	assert.ErrorIs(t, err, ErrUnsupportedNumericType)
}

func TestRegressionNamedTypesCast(t *testing.T) {
	assert.Equal(t, 5, Cast[int](regInt(5)))
	assert.Equal(t, regInt(5), Cast[regInt]("5"))
	assert.Equal(t, regFloat(2.5), Cast[regFloat]("2.5"))
	assert.Equal(t, regStr("10"), Cast[regStr](10))
	assert.Equal(t, regBool(true), Cast[regBool]("true"))
	assert.Equal(t, "x", Cast[string](regStr("x")))
}

func TestRegressionNumberStringParsing(t *testing.T) {
	t.Run("uint64 full range", func(t *testing.T) {
		v, err := TryNumber[uint64]("18446744073709551615")
		require.NoError(t, err)
		assert.Equal(t, uint64(18446744073709551615), v)
	})
	t.Run("int8 overflow is an error", func(t *testing.T) {
		_, err := TryNumber[int8]("300")
		assert.ErrorIs(t, err, strconv.ErrRange)
		_, err = TryNumber[uint8]([]byte("256"))
		assert.ErrorIs(t, err, strconv.ErrRange)
		_, err = TryNumber[int8]("300.5")
		assert.ErrorIs(t, err, strconv.ErrRange)
	})
	t.Run("negative into unsigned is an error", func(t *testing.T) {
		_, err := TryNumber[uint]("-5")
		assert.Error(t, err)
	})
	t.Run("float strings still work", func(t *testing.T) {
		assert.Equal(t, uint(120), Uint("120.0"))
		assert.Equal(t, -120, Int("-120."))
		assert.Equal(t, 1000, Int("1e3"))
		assert.Equal(t, float32(1.5), Float32("1.5"))
	})
	t.Run("int64 boundaries", func(t *testing.T) {
		assert.Equal(t, int64(-9223372036854775808), Int64("-9223372036854775808"))
		assert.Equal(t, int64(9223372036854775807), Int64("9223372036854775807"))
	})
}

func TestRegressionReflectNumericNoPanic(t *testing.T) {
	arr := [2]byte{'1', '2'}
	assert.Equal(t, int64(5), ReflectToInt64(reflect.ValueOf(regStr("5"))))
	assert.Equal(t, int64(12), ReflectToInt64(reflect.ValueOf(regBytes("12"))))
	assert.Equal(t, int64(12), ReflectToInt64(reflect.ValueOf(arr)))
	assert.Equal(t, uint64(5), ToUint64ByReflect(reflect.ValueOf(regStr("5"))))
	assert.Equal(t, uint64(1000), ToUint64ByReflect(reflect.ValueOf("1e3")))
	assert.Equal(t, uint64(12), ReflectToUint64(reflect.ValueOf(arr)))
	assert.Equal(t, 12., ReflectToFloat64(reflect.ValueOf(arr)))
	assert.Equal(t, 12., ReflectToFloat64(reflect.ValueOf(regBytes("12"))))
	assert.Equal(t, "12", ReflectStr(reflect.ValueOf(arr)))
	assert.Equal(t, "12", ReflectStr(reflect.ValueOf(regBytes("12"))))
}

func TestRegressionFloat32ToString(t *testing.T) {
	assert.Equal(t, "0.1", Str(float32(0.1)))
	assert.Equal(t, "0.1", ReflectStr(reflect.ValueOf(float32(0.1))))
	assert.Equal(t, "0.1", Str(0.1))
}

func TestRegressionBoolConsistency(t *testing.T) {
	for _, s := range []string{"1", "t", "T", "true", "TRUE", "True"} {
		assert.True(t, Bool(s), s)
		assert.True(t, ReflectToBool(reflect.ValueOf(s)), s)
		assert.True(t, ReflectToBool(reflect.ValueOf(regStr(s))), s)
		assert.True(t, ReflectToBool(reflect.ValueOf(regBytes(s))), s)
	}
	for _, s := range []string{"", "0", "false", "yes"} {
		assert.False(t, Bool(s), s)
		assert.False(t, ReflectToBool(reflect.ValueOf(s)), s)
		assert.False(t, ReflectToBool(reflect.ValueOf(regBytes(s))), s)
	}
}

func TestRegressionTryToTypePointer(t *testing.T) {
	v, err := TryToType("5", reflect.TypeOf((*int)(nil)))
	require.NoError(t, err)
	require.IsType(t, (*int)(nil), v)
	assert.Equal(t, 5, *(v.(*int)))

	s, err := TryToType(5, reflect.TypeOf((*string)(nil)))
	require.NoError(t, err)
	assert.Equal(t, "5", *(s.(*string)))
}

func TestRegressionTryToTypeChanFunc(t *testing.T) {
	c := make(chan int)
	v, err := TryToType(c, reflect.TypeOf(c))
	require.NoError(t, err)
	assert.Equal(t, c, v)

	_, err = TryToType(c, reflect.TypeOf(make(chan string)))
	assert.ErrorIs(t, err, ErrUnsupportedType)
}

func TestRegressionToMapNilDestination(t *testing.T) {
	var m map[string]int
	require.NoError(t, ToMap(&m, map[string]int{"a": 1}, false))
	assert.Equal(t, map[string]int{"a": 1}, m)

	var nilMap map[string]int
	assert.ErrorIs(t, ToMap(nilMap, map[string]int{"a": 1}, false), ErrInvalidParams)
}

func TestRegressionUnexportedSourceFields(t *testing.T) {
	type src struct {
		A int
		b int
	}
	m := map[string]any{}
	require.NoError(t, ToMap(m, src{A: 1, b: 2}, false))
	assert.Equal(t, map[string]any{"A": 1}, m)

	m2 := map[any]any{}
	require.NoError(t, ToMap(m2, src{A: 1, b: 2}, false))
	assert.Equal(t, map[any]any{"A": 1}, m2)

	m3 := map[string]int{}
	require.NoError(t, ToMap(&m3, src{A: 1, b: 2}, false))
	assert.Equal(t, map[string]int{"A": 1}, m3)

	m4, err := TryMap[string, int](src{A: 1, b: 2})
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"A": 1}, m4)

	type srcByTag struct{ id int }
	type dst struct {
		ID int `json:"id"`
	}
	d, err := Struct[dst](srcByTag{id: 5}, "json")
	require.NoError(t, err)
	assert.Equal(t, 0, d.ID)

	_, err = StructFieldValue(srcByTag{id: 5}, "id")
	assert.ErrorIs(t, err, ErrStructFieldNameUndefined)
}

func TestRegressionStructUnsupportedSourceMessage(t *testing.T) {
	type dst struct{ A int }
	_, err := Struct[dst](42)
	require.ErrorIs(t, err, ErrUnsupportedSourceType)
	assert.Contains(t, err.Error(), "int")
}

func TestRegressionCopyUnexportedFields(t *testing.T) {
	type S struct {
		A int
		b []int
	}
	src := S{A: 1, b: []int{2}}
	assert.Equal(t, src, Copy(src))

	dst, err := TryCopyWithOptions(src, CopyOptions{})
	require.NoError(t, err)
	assert.Equal(t, src, dst)

	dst, err = TryCopyWithOptions(src, CopyOptions{IgnoreUnexportedFields: true})
	require.NoError(t, err)
	assert.Equal(t, S{A: 1}, dst)
}

func TestRegressionCopyPointerAliasingDifferentTypes(t *testing.T) {
	type In struct{ X int }
	type Out struct {
		I In
		P *Out
		Q *In
	}
	for name, cp := range map[string]func(*Out) (*Out, error){
		"TryCopy":            TryCopy[*Out],
		"TryCopyWithOptions": func(o *Out) (*Out, error) { return TryCopyWithOptions(o, CopyOptions{}) },
	} {
		t.Run(name, func(t *testing.T) {
			o := &Out{I: In{X: 7}}
			o.Q = &o.I // same address as o, different type
			o.P = o
			c, err := cp(o)
			require.NoError(t, err)
			assert.NotSame(t, o, c)
			assert.Same(t, c, c.P)
			assert.Equal(t, 7, c.Q.X)
			assert.NotSame(t, o.Q, c.Q)
		})
	}
}

func TestRegressionAnyCopyNil(t *testing.T) {
	v, err := TryAnyCopy(nil)
	assert.NoError(t, err)
	assert.Nil(t, v)
}

func TestRegressionAnySliceIntoShortArray(t *testing.T) {
	var a [1]int
	assert.ErrorIs(t, TryToAnySlice(&a, []int{1, 2}), ErrInvalidParams)

	var b [3]int
	require.NoError(t, TryToAnySlice(&b, []string{"1", "2"}))
	assert.Equal(t, [3]int{1, 2, 0}, b)

	assert.ErrorIs(t, TryToAnySlice([]int{}, []int{1}), ErrInvalidParams)
}

func TestRegressionNumberNoAllocs(t *testing.T) {
	// Box the arguments up front: whether the compiler keeps the caller's
	// interface box on the stack depends on the Go version. This test checks
	// that the conversion itself does not allocate.
	var (
		bs any = []byte("12345")
		n  any = int64(100500)
		s  any = "12345"
		nb any = regBytes("12345")
	)
	allocs := testing.AllocsPerRun(100, func() {
		_ = Int(nb)
		_ = Int(bs)
		_ = Int(n)
		_ = Int(s)
		_ = Float64(s)
	})
	assert.Equal(t, 0., allocs)
}
