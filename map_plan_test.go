package gocast

import (
	"database/sql/driver"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mapPlanValuer struct{ v string }

func (v mapPlanValuer) Value() (driver.Value, error) { return "valued:" + v.v, nil }

type mapPlanKey string

type mapPlanSrc struct {
	ID     int           `json:"id"`
	Name   string        `json:"name,omitempty"`
	Zero   int           `json:"zero,omitempty"`
	Tags   []int         `json:"tags"`
	Val    mapPlanValuer `json:"val"`
	Secret string        `json:"-"`
	NoTag  int
	hidden int
}

func TestTryMapStructPlan(t *testing.T) {
	src := mapPlanSrc{ID: 1, Tags: []int{1, 2}, Val: mapPlanValuer{"x"}, Secret: "s", NoTag: 3, hidden: 4}

	m, err := TryMap[string, any](src, "json")
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"id": 1, "tags": []int{1, 2}, "val": "valued:x", "NoTag": 3}, m)

	// composite values are copied, not aliased
	m["tags"].([]int)[0] = 100
	assert.Equal(t, 1, src.Tags[0])

	// without tags every exported field is emitted by its Go name
	m, err = TryMap[string, any](src)
	require.NoError(t, err)
	assert.Len(t, m, 7)
	assert.Equal(t, "s", m["Secret"])
	assert.NotContains(t, m, "hidden")

	// named and interface key types
	mk, err := TryMap[mapPlanKey, int](struct{ A, B int }{1, 2})
	require.NoError(t, err)
	assert.Equal(t, map[mapPlanKey]int{"A": 1, "B": 2}, mk)
	ma, err := TryMap[any, any](struct{ A int }{1})
	require.NoError(t, err)
	assert.Equal(t, map[any]any{"A": 1}, ma)

	// ToMap uses the same field rules
	dst := map[mapPlanKey]string{}
	require.NoError(t, ToMap(dst, src, false, "json"))
	assert.Equal(t, map[mapPlanKey]string{"id": "1", "tags": "[1 2]", "val": "{x}", "NoTag": "3"}, dst)
}

func TestTryMapFromMapKeys(t *testing.T) {
	m, err := TryMap[string, any](map[string]any{"a": 1, "b": []int{1}})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"a": 1, "b": []int{1}}, m)

	mi, err := TryMap[int, string](map[string]any{"1": 1, "2": "x"})
	require.NoError(t, err)
	assert.Equal(t, map[int]string{1: "1", 2: "x"}, mi)

	_, err = TryMap[int, string](map[string]any{"x": 1})
	assert.ErrorContains(t, err, `"x" map key`)
}

func TestTryMapConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			m, err := TryMap[string, any](mapPlanSrc{ID: i}, "json")
			assert.NoError(t, err)
			assert.Equal(t, i, m["id"])
		}(i)
	}
	wg.Wait()
}
