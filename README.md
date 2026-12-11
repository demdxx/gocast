# GoCast

[![GoDoc](https://pkg.go.dev/badge/github.com/demdxx/gocast/v2.svg)](https://pkg.go.dev/github.com/demdxx/gocast/v2)
[![Build Status](https://github.com/demdxx/gocast/workflows/Tests/badge.svg)](https://github.com/demdxx/gocast/actions?workflow=Tests)
[![Go Report Card](https://goreportcard.com/badge/github.com/demdxx/gocast/v2)](https://goreportcard.com/report/github.com/demdxx/gocast/v2)
[![Coverage Status](https://coveralls.io/repos/github/demdxx/gocast/badge.svg?branch=master)](https://coveralls.io/github/demdxx/gocast?branch=master)

GoCast is a Go library for runtime type conversion, deep copying, and struct/map
manipulation using reflection and generics. It is designed for scenarios where
data arrives as `any` — from JSON decoding, configuration files, ORM rows, or
dynamic APIs — and must be coerced into concrete Go types without boilerplate.

**Requires Go 1.21+**

## Features

- **Universal type casting** — `Cast[T]`, `TryCast[T]`, `Number[T]`, `Str`, `Bool` and their `Context` / `Try` variants
- **Deep copy** — circular-reference–safe `TryCopy`, `Copy`; advanced `TryCopyWithOptions` with depth and field-filter controls
- **Struct mapping** — populate a struct from a map or another struct using struct-tag–driven field resolution (`json`, `field`, `sql`, …); per-type field metadata is cached
- **Named types** — `type ID int64`, `type Name string`, `type Raw []byte` and pointers to them convert like their underlying types
- **Map conversion** — convert structs and maps into typed `map[K]V` with optional recursive field processing
- **Slice conversion** — convert typed slices, `[]any` and arrays element by element
- **Fast paths** — builtin scalars, `[]any` and `map[string]any` (typical decoded JSON) are converted without reflection
- **Struct walking** — `StructWalk` visits every field recursively with full path tracking
- **Custom types** — implement `CastSetter` for full control over how a type is populated

## Installation

```sh
go get github.com/demdxx/gocast/v2
```

```go
import gocast "github.com/demdxx/gocast/v2"
```

## Quick Start

```go
// String conversion
gocast.Str(8)                    // "8"
gocast.Str(8.31)                 // "8.31"
gocast.Str(1234567.0)            // "1234567" (exponent only below 1e-6 and from 1e21)
gocast.Str([]byte("hello"))      // "hello"
gocast.Str(nil)                  // ""

// Numeric conversion (fast — no reflection for common types)
gocast.Number[int](8.31)         // 8
gocast.Number[int]("8")          // 8
gocast.Number[int](true)         // 1
gocast.Number[float32]("2.12")   // 2.12
gocast.Number[int8](300)         // 44 (wraps around like a Go conversion)

n, err := gocast.TryNumber[int8](300) // 44, error wrapping strconv.ErrRange

// Generic cast (handles struct ↔ map conversions too)
var v any = 8
gocast.Cast[int](v)              // 8
gocast.Cast[float64]("2.")       // 2.0

val, err := gocast.TryCast[int]("123.2") // 123, nil

// Struct → map
res := gocast.Map[string, any](struct{ ID int64 }{ID: 1})
// map[string]any{"ID": int64(1)}

// Deep copy
copied, err := gocast.TryCopy(map[string]any{"key": []int{1, 2, 3}})
```

## Type Conversion

Functions follow a consistent naming convention:

| Pattern            | Behaviour                                           |
| ------------------ | --------------------------------------------------- |
| `TryX(v)`          | Returns `(T, error)`                                |
| `X(v)`             | Returns `T`, zero value on error                    |
| `XContext(ctx, v)` | Same as above, passes context to `CastSetter` hooks |

```go
// All return (T, error)
val, err := gocast.TryCast[int](src)
val, err := gocast.TryCastContext[int](ctx, src, "json")
val, err := gocast.TryNumber[float64](src)
val, err := gocast.TryStr(src)

// All return T (zero on error)
gocast.Cast[int](src)
gocast.Number[float64](src)
gocast.Str(src)
gocast.Bool(src)
gocast.Int(src)
gocast.Int64(src)
gocast.Float64(src)
```

### Numbers

- Strings are parsed with the bit size and sign of the target type:
  `TryNumber[int8]("300")` returns an error wrapping `strconv.ErrRange`, and a
  negative string for an unsigned target is a syntax error. Strings with a
  fraction or exponent (`"12.5"`, `"1e3"`) are accepted for integer targets and
  truncated.
- `TryNumber` also reports integer and float values that do not fit into the
  target type (`300` → `int8`, `-1` → `uint`, NaN or ±Inf → any integer,
  `1e300` → `float32`). The returned value is the same as `Number` would return.
  The fractional part of a float is dropped without an error (`127.9` → `127`).
- `Number`, `Int*`, `Uint*`, `Float*`, and the generic `Cast`, `TryCast`, `To`,
  `Slice` and `Map` conversions do not check the range: like a Go conversion,
  they wrap around (`Int8(300) == 44`).
- Named numeric, string and byte-slice types and pointers to them are supported:
  `Int(MyInt(5))`, `Int(MyStr("5"))`, `Cast[MyInt]("7")`. A nil pointer converts
  to `0`.

### Strings

Floats are formatted with the shortest representation that round-trips. Plain
decimal notation is used, and exponent notation only below `1e-6` and from
`1e21`, as in `encoding/json`. Named float types are formatted the same way unless
they implement `fmt.Stringer`, `error` or `fmt.Formatter`.

```go
gocast.Str(1234567.0)       // "1234567"
gocast.Str(float32(0.1))    // "0.1"
gocast.Str(1.5e-7)          // "1.5e-7"
gocast.Str(1e21)            // "1e+21"
```

### Booleans

`Bool` returns `true` for `"1"`, `"t"`, `"T"` and `"true"` in any case, for
non-zero numbers and for non-empty slices and maps.

### Time

`ParseTime` tries the RFC 1123, RFC 3339, Unix/Ruby date, RFC 822/850 layouts and
`2006-01-02`, `2006-01-02 15:04:05`, `2006/01/02`, `2006/01/02 15:04:05`. It checks only
the layouts that match the shape of the input first, so common formats parse without
allocations. Custom layouts can be passed explicitly:

```go
t, err := gocast.ParseTime("2024-01-02")
t, err  = gocast.ParseTime("02.01.2024", "02.01.2006")
```

`time.Time` and `*time.Time` destinations (struct fields, `TryCast[time.Time]`) accept
strings in these layouts, `time.Time` values and Unix seconds as any integer type,
float (fractional seconds) or `json.Number`.

## Deep Copy

`TryCopy` handles circular references automatically via a visited-pointer map.

```go
// Returns (T, error)
copied, err := gocast.TryCopy(original)

// Panics on error — use when the input type is known to be safe
copied := gocast.Copy(original)

// Type-safe helpers for slices and maps
copiedSlice := gocast.CopySlice([]int{1, 2, 3})
copiedMap   := gocast.CopyMap(map[string]int{"a": 1})

// Copy any interface value with type preservation
copied, err := gocast.TryAnyCopy(src)
copied       = gocast.AnyCopy(src)
```

### Copy with options

```go
opts := gocast.CopyOptions{
    MaxDepth:               5,     // zero means unlimited
    IgnoreUnexportedFields: true,  // skip unexported struct fields
    IgnoreCircularRefs:     false, // false = preserve cycle, true = break cycle
}
copied, err := gocast.TryCopyWithOptions(original, opts)
```

### Circular reference example

```go
type Node struct {
    Value int
    Next  *Node
}
node1 := &Node{Value: 1}
node2 := &Node{Value: 2}
node1.Next = node2
node2.Next = node1 // cycle

// TryCopy preserves the cycle in the copy
copied, err := gocast.TryCopy(node1)
// copied.Next.Next == copied  ✓
```

## Struct Mapping

```go
type User struct {
    ID    uint64 `json:"id"`
    Email string `json:"email"`
}

// Populate from a map (tag-driven key resolution)
var u User
err := gocast.TryCopyStruct(&u, map[string]any{"id": 19, "email": "user@example.com"}, "json")

// Or use the generic helper
u, err := gocast.Struct[User](map[string]any{"id": 19, "email": "user@example.com"}, "json")
```

Field resolution rules:

- The first element of `tags` is a comma-separated list of tag names (`"json"`,
  `"db,json"`); the first non-empty tag wins. An empty tag name means the default
  list `field, schema, sql, json, xml, yaml`. Only the first `tags` element names
  the fields; the whole list is passed down to nested conversions.
- A field is looked up by its tag name first, then by its Go name.
- A field tagged `"-"` (`json:"-"`) is skipped when copying into a struct and is
  not emitted by `Map`, `ToMap` and `StructFieldNames`. Without tags, every field
  is matched by its Go name.
- Source maps can have `string`, named string, `any` or other key types; non-string
  keys are matched by their string form (`map[int]any{1: …}` fills `json:"1"`).
- Fields missing from the source are reset to their zero value, and unexported
  fields are left untouched.
- Field metadata is computed once per destination type and tag, and reused by later calls.

### Individual field access

```go
// Get
id, err := gocast.StructFieldValue(u, "ID")

// Set
err := gocast.SetStructFieldValue(context.Background(), &u, "ID", uint64(19))
err  = gocast.SetStructFieldValue(context.Background(), &u, "Email", "user@example.com")
```

## Map Conversion

```go
type Product struct {
    ID    int64  `json:"id"`
    Title string `json:"title"`
}

src := Product{ID: 1, Title: "Gopher Plush"}

// Struct → map[string]any using json tags
m := gocast.Map[string, any](src, "json")
// map[string]any{"id": int64(1), "title": "Gopher Plush"}

// With recursive nested struct conversion
m, err := gocast.TryMapRecursive[string, any](src, "json")

// Map → map with key/value type conversion
m2 := gocast.Map[string, string](map[int]int{1: 2})
// map[string]string{"1": "2"}
```

## Slice Conversion

```go
// Typed slice → typed slice
ids := gocast.Slice[int]([]string{"1", "2", "3"})       // []int{1, 2, 3}
strs, err := gocast.TrySlice[string]([]int{1, 2})       // []string{"1", "2"}, nil

// Any slice or array (e.g. []any from JSON) → typed slice
nums, err := gocast.TryAnySlice[float64]([]any{1, "2.5", true}) // []float64{1, 2.5, 1}, nil

// Into an existing slice or array
var dst []int
err = gocast.TryToAnySlice(&dst, []any{"4", 5})         // dst == []int{4, 5}
```

On error, `TryAnySlice` and `AnySlice` return the slice with the elements
converted so far and zero values after them. Destination elements that implement
`CastSetter` are filled through it.

## Struct Walking

`StructWalk` visits every exported field recursively. It is useful for populating
structs from external sources (env vars, INI files, config maps).

```go
err := gocast.StructWalk(ctx, &cfg, func(
    ctx    context.Context,
    obj    gocast.StructWalkObject,
    field  gocast.StructWalkField,
    path   []string,
) error {
    // path is the list of parent field names leading to this field
    key := strings.Join(append(path, field.Name()), ".")
    if v, ok := source[key]; ok {
        return field.SetValue(ctx, v)
    }
    return nil
})

// Use a struct tag to name path segments
err = gocast.StructWalk(ctx, &cfg, walker, gocast.WalkWithPathTag("json"))

// Or a custom function
err = gocast.StructWalk(ctx, &cfg, walker, gocast.WalkWithPathExtractor(
    func(ctx context.Context, obj gocast.StructWalkObject, field gocast.StructWalkField, path []string) string {
        return strings.ToLower(field.Name())
    },
))
```

Return `gocast.ErrWalkSkip` from the walker to skip nested fields of a struct.
Return `gocast.ErrWalkStop` to stop the walk entirely (converted to `nil` by `StructWalk`).

## Custom Types

Implement `CastSetter` to control how a type is populated during struct mapping
or slice/map conversion:

```go
type Money int64

func (m *Money) CastSet(ctx context.Context, v any) error {
    switch val := v.(type) {
    case Money:
        *m = val
    default:
        *m = Money(gocast.Float64(v) * 1_000_000)
    }
    return nil
}

type Order struct {
    ID    int64
    Total Money
}

var order Order
err := gocast.TryCopyStruct(&order, map[string]any{
    "ID":    1,
    "Total": "12000.00",
})
// order.Total == 12_000_000_000
```

## Error Handling

```go
// Try* variants — always return an error
copied, err := gocast.TryCopy(v)
val,    err := gocast.TryCast[int](v)

// Non-Try variants — return zero value on error (never panic)
val  := gocast.Cast[int](v)
val  := gocast.Number[int](v)

// Copy / CopySlice / CopyMap — panic on unsupported type (e.g. chan, func)
copied := gocast.Copy(v)
```

Errors are wrapped and can be inspected with `errors.Is`:

```go
_, err := gocast.TryCast[int](make(chan int))
errors.Is(err, gocast.ErrUnsupportedNumericType) // true

_, err = gocast.TryNumber[int8](300)
errors.Is(err, strconv.ErrRange) // true

_, err = gocast.TryCopy(make(chan int))
errors.Is(err, gocast.ErrCopyUnsupportedType) // true
```

## Benchmarks

Conversions between builtin scalars (`string`, `[]byte`, `bool`, ints, uints,
floats), into `any`, from `[]any` and from `map[K]any` skip reflection; named types,
`CastSetter`, structs and other kinds use the reflection path with the same results.

```
goos: darwin / goarch: arm64 / cpu: Apple M2 Ultra

BenchmarkBool-24                                   3.44 ns/op      0 B/op   0 allocs/op
BenchmarkToFloat-24                               11.91 ns/op      0 B/op   0 allocs/op
BenchmarkToInt-24                                 14.64 ns/op      0 B/op   0 allocs/op
BenchmarkToString-24                               1.99 ns/op      0 B/op   0 allocs/op
BenchmarkIsEmpty-24                                2.68 ns/op      0 B/op   0 allocs/op

BenchmarkTryCastBasic/string_to_int-24            20.61 ns/op      0 B/op   0 allocs/op
BenchmarkTryCastBasic/int_to_string-24            18.57 ns/op      5 B/op   1 allocs/op
BenchmarkTryCastBasic/any_to_float64-24            6.61 ns/op      0 B/op   0 allocs/op

BenchmarkTryAnySlice/any_to_int-24               116.8  ns/op    104 B/op   2 allocs/op
BenchmarkTryAnySlice/any_to_string-24            155.6  ns/op    184 B/op   2 allocs/op
BenchmarkTryAnySlice/strings_to_int-24           169.7  ns/op    104 B/op   2 allocs/op

BenchmarkTryMap/map_string_any_to_string_any-24  223.9  ns/op    336 B/op   2 allocs/op
BenchmarkTryMap/map_any_to_string_string-24      278.1  ns/op    339 B/op   3 allocs/op
BenchmarkTryMap/struct_to_string_any-24         1249    ns/op   1464 B/op  20 allocs/op

BenchmarkCopy/simple_int-24                        9.01 ns/op      8 B/op   1 allocs/op
BenchmarkCopy/simple_string-24                    37.06 ns/op     32 B/op   2 allocs/op
BenchmarkCopy/simple_struct-24                    89.85 ns/op     48 B/op   2 allocs/op
BenchmarkCopy/complex_struct-24                  757.4  ns/op    632 B/op  18 allocs/op
BenchmarkCopy/slice-24                           195.6  ns/op    152 B/op   4 allocs/op
BenchmarkCopy/map-24                             621.2  ns/op    504 B/op  23 allocs/op

BenchmarkCopyStructFromMap-24                    394.8  ns/op    168 B/op   5 allocs/op
BenchmarkGetSetFieldValue/get-24                  43.76 ns/op     16 B/op   1 allocs/op
BenchmarkGetSetFieldValue/set-24                  99.28 ns/op     32 B/op   2 allocs/op

BenchmarkParseTimeLayouts/RFC3339-24              27.93 ns/op      0 B/op   0 allocs/op
BenchmarkParseTimeLayouts/2006-01-02-24           52.44 ns/op      0 B/op   0 allocs/op
BenchmarkParseTimeLayouts/2006/01/02_15:04:05-24  84.28 ns/op      0 B/op   0 allocs/op
```

Run benchmarks locally:

```sh
make bench
```

## API Reference

### Type Conversion

```go
func Cast[R, T any](v T, tags ...string) R
func TryCast[R, T any](v T, tags ...string) (R, error)
func CastContext[R, T any](ctx context.Context, v T, tags ...string) R
func TryCastContext[R, T any](ctx context.Context, v T, tags ...string) (R, error)

func CastRecursive[R, T any](v T, tags ...string) R
func TryCastRecursive[R, T any](v T, tags ...string) (R, error)

func Number[R Numeric](v any) R
func TryNumber[R Numeric](v any) (R, error)

func Str(v any) string           // string conversion
func Bool(v any) bool            // bool conversion
func Int(v any) int              // integer helpers
func Int8(v any) int8
func Int16(v any) int16
func Int32(v any) int32
func Int64(v any) int64
func Uint(v any) uint
func Uint8(v any) uint8
func Uint16(v any) uint16
func Uint32(v any) uint32
func Uint64(v any) uint64
func Float64(v any) float64
func Float32(v any) float32
```

### Deep Copy

```go
func TryCopy[T any](src T) (T, error)
func Copy[T any](src T) T

func TryCopyWithOptions[T any](src T, opts CopyOptions) (T, error)

func CopySlice[T any](src []T) []T
func CopyMap[K comparable, V any](src map[K]V) map[K]V

func TryAnyCopy(src any) (any, error)
func AnyCopy(src any) any
```

### Slices

```go
func TrySlice[R, S any](src []S, tags ...string) ([]R, error)
func Slice[R, S any](src []S, tags ...string) []R
func TryAnySlice[R any](src any, tags ...string) ([]R, error)
func AnySlice[R any](src any, tags ...string) []R
func TryToAnySlice(dst, src any, tags ...string) error
```

### Struct & Map

```go
func TryCopyStruct(dst, src any, tags ...string) error
func Struct[R any](src any, tags ...string) (R, error)

func ToMap(dst, src any, recursive bool, tags ...string) error
func Map[K comparable, V any](src any, tags ...string) map[K]V
func TryMap[K comparable, V any](src any, tags ...string) (map[K]V, error)
func MapRecursive[K comparable, V any](src any, tags ...string) map[K]V
func TryMapRecursive[K comparable, V any](src any, tags ...string) (map[K]V, error)
func ToMapFrom(src any, recursive bool, tags ...string) (map[any]any, error)

func StructFieldValue(st any, names ...string) (any, error)
func SetStructFieldValue(ctx context.Context, st any, name string, value any) error
func StructFieldNames(st any, tag string) []string
func StructFieldTags(st any, tag string) map[string]string

func StructWalk(ctx context.Context, v any, walker func(...) error, options ...WalkOption) error
func WalkWithPathTag(tagName string) WalkOption
func WalkWithPathExtractor(fn func(...) string) WalkOption
```

### Utilities

```go
func IsEmpty(v any) bool
func IsNil(v any) bool
func IsStr(v any) bool
func IsSlice(v any) bool
func IsMap(v any) bool
func IsStruct(v any) bool
func ParseTime(tm string, tmFmt ...string) (time.Time, error)
func Or[T comparable](vals ...T) T
func IfThen[T any](cond bool, a, b T) T
func Ptr[T any](v T) *T
func PtrAsValue[T any](v *T) T
```

### Errors

```go
var ErrInvalidParams                 = errors.New("invalid params")
var ErrUnsupportedType               = errors.New("unsupported destination type")
var ErrUnsupportedSourceType         = errors.New("unsupported source type")
var ErrUnsettableValue               = errors.New("can't set value")
var ErrUnsupportedNumericType        = errors.New("unsupported numeric type")
var ErrStructFieldNameUndefined      = errors.New("struct field name undefined")
var ErrStructFieldValueCantBeChanged = errors.New("struct field value cant be changed")
var ErrCopyUnsupportedType           = errors.New("copy: unsupported type")
var ErrCopyInvalidValue              = errors.New("copy: invalid value")
var ErrWalkSkip                      = errors.New("skip field walk")
var ErrWalkStop                      = errors.New("stop field walk")
```

### Deprecated

The following identifiers are deprecated and will be removed in v3:

| Identifier                 | Replacement                      |
| -------------------------- | -------------------------------- |
| `MustCopy[T]`              | `Copy[T]`                        |
| `Float(v)`                 | `Float64(v)`                     |
| `ToUint64ByReflect(v)`     | `ReflectToUint64(v)`             |
| `ShallowCopy[T]`           | direct assignment                |
| `Any` struct               | top-level conversion functions   |
| `ErrCopyCircularReference` | _(never returned; remove usage)_ |

## Examples

See the [examples/](examples/) directory for runnable usage examples and the
[test files](.) for comprehensive coverage of all API paths.

## License

GoCast is released under the MIT License. See the [LICENSE](LICENSE) file for details.
