//go:build go1.20

package gocast

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// any satisfies comparable only since Go 1.20.
func TestTryMapAnyKeys(t *testing.T) {
	ma, err := TryMap[any, any](struct{ A int }{1})
	require.NoError(t, err)
	assert.Equal(t, map[any]any{"A": 1}, ma)

	mm, err := TryMap[any, any](map[any]any{1: "a", "b": 2})
	require.NoError(t, err)
	assert.Equal(t, map[any]any{1: "a", "b": 2}, mm)
}
