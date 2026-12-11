package gocast

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTryAnySliceFastPath(t *testing.T) {
	n := 5
	st := struct{ A int }{1}

	ints, err := TryAnySlice[int]([]any{"1", 2, 3.7, nil, regInt(4), &n, true})
	require.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3, 0, 4, 5, 1}, ints)

	// errors keep the elements converted so far, like the reflection path
	ints, err = TryAnySlice[int]([]any{"1", "bad", "3"})
	assert.Error(t, err)
	assert.Equal(t, []int{1, 0, 0}, ints)
	assert.Equal(t, []int{1, 0, 0}, AnySlice[int]([]any{"1", "bad", "3"}))

	strs, err := TryAnySlice[string]([]int{1, -2})
	require.NoError(t, err)
	assert.Equal(t, []string{"1", "-2"}, strs)

	// pointers are dereferenced, other values are kept as is
	anys, err := TryAnySlice[any]([]any{nil, 1, "a", &n, &st, st})
	require.NoError(t, err)
	assert.Equal(t, []any{nil, 1, "a", 5, st, st}, anys)

	empty, err := TryAnySlice[int]([]any(nil))
	require.NoError(t, err)
	assert.NotNil(t, empty)
	assert.Empty(t, empty)

	// sources and targets outside the fast path still work
	named, err := TryAnySlice[regInt]([]any{"7"})
	require.NoError(t, err)
	assert.Equal(t, []regInt{7}, named)
	arr, err := TryAnySlice[int]([2]any{"1", 2})
	require.NoError(t, err)
	assert.Equal(t, []int{1, 2}, arr)
	_, err = TryAnySlice[int](nil)
	assert.ErrorIs(t, err, ErrInvalidParams)
}

func TestNumberNilPointer(t *testing.T) {
	var p *int
	n, err := TryNumber[int](p)
	assert.NoError(t, err)
	assert.Equal(t, 0, n)
	assert.Equal(t, 0, Int(p))
	assert.Equal(t, []int{0}, AnySlice[int]([]any{p}))
}
