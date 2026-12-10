package gocast

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

type (
	kInt     int
	kInt8    int8
	kInt16   int16
	kInt32   int32
	kInt64   int64
	kUint    uint
	kUint8   uint8
	kUint16  uint16
	kUint32  uint32
	kUint64  uint64
	kUintptr uintptr
	kFloat32 float32
	kFloat64 float64
	kBool    bool
	kString  string
	kBytes   []byte
	kArray   [2]byte
	kStruct  struct{}
	kInts    []int
)

// TestNamedNumberKinds covers every kind handled by namedNumber/numberAt and
// reflectNumber, both by value and through pointers.
func TestNamedNumberKinds(t *testing.T) {
	str := kString("12")
	strPtr := &str
	values := []struct {
		name string
		v    any
		want int64
	}{
		{"int", kInt(12), 12},
		{"int8", kInt8(12), 12},
		{"int16", kInt16(12), 12},
		{"int32", kInt32(12), 12},
		{"int64", kInt64(12), 12},
		{"uint", kUint(12), 12},
		{"uint8", kUint8(12), 12},
		{"uint16", kUint16(12), 12},
		{"uint32", kUint32(12), 12},
		{"uint64", kUint64(12), 12},
		{"uintptr", kUintptr(12), 12},
		{"float32", kFloat32(12), 12},
		{"float64", kFloat64(12), 12},
		{"bool_true", kBool(true), 1},
		{"bool_false", kBool(false), 0},
		{"string", kString("12"), 12},
		{"bytes", kBytes("12"), 12},
		{"array", kArray{'1', '2'}, 12},
		{"ptr_ptr", &strPtr, 12},
	}
	for _, tt := range values {
		t.Run(tt.name, func(t *testing.T) {
			n, err := TryNumber[int64](tt.v)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, n)

			rv := reflect.New(reflect.TypeOf(tt.v))
			rv.Elem().Set(reflect.ValueOf(tt.v))
			n, err = reflectNumber[int64](rv)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, n)
			n, err = reflectNumber[int64](reflect.ValueOf(tt.v))
			assert.NoError(t, err)
			assert.Equal(t, tt.want, n)
		})
	}

	t.Run("nil_pointer", func(t *testing.T) {
		n, err := TryNumber[int64]((*kInt)(nil))
		assert.NoError(t, err)
		assert.Equal(t, int64(0), n)
		n, err = reflectNumber[int64](reflect.Value{})
		assert.NoError(t, err)
		assert.Equal(t, int64(0), n)
	})

	for _, v := range []any{kStruct{}, kInts{1}, &kInts{1}} {
		_, err := TryNumber[int64](v)
		assert.ErrorIs(t, err, ErrUnsupportedNumericType)
		_, err = reflectNumber[int64](reflect.ValueOf(v))
		assert.ErrorIs(t, err, ErrUnsupportedNumericType)
	}
}
