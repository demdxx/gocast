package gocast

import "testing"

func BenchmarkTryAnySlice(b *testing.B) {
	anyInts := []any{"1", 2, 3.0, "4", 5, int64(6), 7, uint8(8), "9", 10}
	b.Run("any_to_int", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryAnySlice[int](anyInts)
		}
	})
	b.Run("any_to_string", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryAnySlice[string](anyInts)
		}
	})
	b.Run("any_to_any", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryAnySlice[any](anyInts)
		}
	})
	b.Run("strings_to_int", func(b *testing.B) {
		src := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryAnySlice[int](src)
		}
	})
	b.Run("ints_to_float64", func(b *testing.B) {
		src := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = TryAnySlice[float64](src)
		}
	})
	b.Run("AnySlice_any_to_int", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = AnySlice[int](anyInts)
		}
	})
}
