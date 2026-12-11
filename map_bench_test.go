package gocast

import (
	"testing"
	"time"
)

type mapBenchInner struct {
	A int    `json:"a"`
	B string `json:"b"`
}

type mapBenchStruct struct {
	ID      int64             `json:"id"`
	Name    string            `json:"name"`
	Email   string            `json:"email,omitempty"`
	Age     int               `json:"age"`
	Score   float64           `json:"score"`
	Active  bool              `json:"active"`
	Tags    []string          `json:"tags"`
	City    string            `json:"city"`
	Created time.Time         `json:"created"`
	Inner   mapBenchInner     `json:"inner"`
	Attrs   map[string]string `json:"attrs"`
	Secret  string            `json:"-"`
	hidden  int               // unexported fields are skipped
}

var mapBenchSrc = mapBenchStruct{ID: 1, Name: "n", Age: 30, Score: 1.5, Active: true, Tags: []string{"a"},
	City: "c", Inner: mapBenchInner{1, "b"}, Attrs: map[string]string{"k": "v"}, Secret: "s", hidden: 1}

func BenchmarkTryMap(b *testing.B) {
	b.Run("struct_to_string_any", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryMap[string, any](mapBenchSrc, "json")
		}
	})
	b.Run("struct_recursive", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryMapRecursive[string, any](mapBenchSrc, "json")
		}
	})
	b.Run("map_any_to_string_string", func(b *testing.B) {
		src := map[string]any{"a": 1, "b": "x", "c": 2.5, "d": true, "e": int64(7), "f": "y"}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryMap[string, string](src)
		}
	})
	b.Run("map_string_any_to_string_any", func(b *testing.B) {
		src := map[string]any{"a": 1, "b": "x", "c": 2.5, "d": true, "e": int64(7), "f": "y"}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryMap[string, any](src)
		}
	})
	b.Run("map_int_int_to_string_string", func(b *testing.B) {
		src := map[int]int{1: 2, 3: 4, 5: 6, 7: 8}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryMap[string, string](src)
		}
	})
	b.Run("ToMap_struct", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			dst := map[string]any{}
			_ = ToMap(dst, mapBenchSrc, false, "json")
		}
	})
}
