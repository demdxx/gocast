package gocast

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type planKeyStr string

type planTarget struct {
	ID      int        `json:"id"`
	Name    string     `json:"name,omitempty"`
	Secret  string     `json:"-"`
	Created time.Time  `json:"created"`
	Updated *time.Time `json:"updated"`
	NoTag   string
}

func TestCopyStructSkipsDashTag(t *testing.T) {
	var dst planTarget
	err := TryCopyStruct(&dst, map[string]any{"id": 1, "name": "n", "Secret": "leak", "-": "leak"}, "json")
	require.NoError(t, err)
	assert.Equal(t, 1, dst.ID)
	assert.Equal(t, "n", dst.Name)
	assert.Empty(t, dst.Secret)

	// struct source
	var dst2 planTarget
	require.NoError(t, TryCopyStruct(&dst2, struct{ Secret string }{"leak"}, "json"))
	assert.Empty(t, dst2.Secret)

	// without tags the field is copied by its Go name
	var dst3 planTarget
	require.NoError(t, TryCopyStruct(&dst3, map[string]any{"Secret": "ok"}))
	assert.Equal(t, "ok", dst3.Secret)
}

func TestStructToMapSkipsDashTag(t *testing.T) {
	m, err := TryMap[string, any](planTarget{ID: 1, Secret: "leak"}, "json")
	require.NoError(t, err)
	assert.NotContains(t, m, "Secret")
	assert.NotContains(t, m, "-")
	assert.Contains(t, m, "id")
	assert.NotContains(t, m, "name", "omitempty")

	assert.NotContains(t, StructFieldNames(planTarget{}, "json"), "Secret")
}

func TestCopyStructMapKeyTypes(t *testing.T) {
	tests := []struct {
		name string
		src  any
	}{
		{"string_keys", map[string]any{"id": 2, "name": "x"}},
		{"named_string_keys", map[planKeyStr]any{"id": 2, "name": "x"}},
		{"any_keys", map[any]any{"id": 2, "name": "x"}},
		{"any_named_keys", map[any]any{planKeyStr("id"): 2, planKeyStr("name"): "x"}},
		{"go_names", map[string]any{"ID": 2, "Name": "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var dst planTarget
			require.NoError(t, TryCopyStruct(&dst, tt.src, "json"))
			assert.Equal(t, 2, dst.ID)
			assert.Equal(t, "x", dst.Name)
		})
	}

	// int keys are matched by their string form
	var dst struct {
		A int `json:"1"`
		B int `json:"2"`
	}
	require.NoError(t, TryCopyStruct(&dst, map[int]string{1: "10", 2: "20"}, "json"))
	assert.Equal(t, 10, dst.A)
	assert.Equal(t, 20, dst.B)

	// tag name has priority over the Go name
	var pr struct {
		Name string `json:"title"`
	}
	require.NoError(t, TryCopyStruct(&pr, map[any]any{"Name": "go", planKeyStr("title"): "tag"}, "json"))
	assert.Equal(t, "tag", pr.Name)
}

func TestCopyStructTimeFields(t *testing.T) {
	var dst planTarget
	require.NoError(t, TryCopyStruct(&dst, map[string]any{
		"created": "2024-01-02T03:04:05Z",
		"updated": "2024-02-03",
	}, "json"))
	assert.Equal(t, time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC), dst.Created)
	require.NotNil(t, dst.Updated)
	assert.Equal(t, time.Date(2024, 2, 3, 0, 0, 0, 0, time.UTC), *dst.Updated)

	// missing values reset the fields without panicking
	require.NoError(t, TryCopyStruct(&dst, map[string]any{}, "json"))
	assert.True(t, dst.Created.IsZero())
	assert.Nil(t, dst.Updated)
}

func TestCopyStructConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var dst planTarget
			assert.NoError(t, TryCopyStruct(&dst, map[string]any{"id": i}, "json"))
			assert.Equal(t, i, dst.ID)
		}(i)
	}
	wg.Wait()
}

func TestParseTimeShapes(t *testing.T) {
	// The fast path must pick the same layout as a full scan of timeFormats.
	ref := time.Date(2024, 1, 2, 15, 4, 5, 123456789, time.FixedZone("X", 3*3600))
	inputs := []string{"2024-01-02 ", "garbage-input", "2024-01-02T15:04:05", "02 Jan 24 15:04 +0300x"}
	for _, f := range timeFormats {
		inputs = append(inputs, ref.Format(f))
	}
	for _, s := range inputs {
		var (
			want    time.Time
			wantErr error
		)
		for _, f := range timeFormats {
			if want, wantErr = time.Parse(f, s); wantErr == nil {
				break
			}
		}
		got, err := ParseTime(s)
		assert.Equal(t, wantErr, err, s)
		assert.True(t, want.Equal(got), s)
		assert.Equal(t, want.Location().String(), got.Location().String(), s)
	}
}

func BenchmarkCopyStructFromMap(b *testing.B) {
	src := map[string]any{"id": 1, "name": "n", "Secret": "x", "created": "2024-01-02T03:04:05Z"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var dst planTarget
		_ = TryCopyStruct(&dst, src, "json")
	}
}

func BenchmarkParseTimeLayouts(b *testing.B) {
	for _, s := range []string{"2024-01-02T03:04:05Z", "2024-01-02", "2024/01/02 15:04:05", "02 Jan 24 15:04 MST"} {
		b.Run(s, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_, _ = ParseTime(s)
			}
		})
	}
}
