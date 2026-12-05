Before Go 1.18 you wrote `SumInts` and `SumFloats`, or took `interface{}` and lost type safety. **Type parameters** let one function work for many types, checked at compile time:

```go
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

lengths := Map([]string{"go", "gopher"}, func(s string) int { return len(s) }) // [2 6]
```

The type parameters go in square brackets before the normal parameters. The caller rarely writes them: Go **infers** `T = string` and `U = int` from the arguments. You write them only when nothing tells the compiler, as in `NewSet[string]()`.

## Constraints

Each type parameter has a **constraint**: an interface that says what the type must support. The body may only do what the constraint allows.

- `any` allows every type, so you can store, pass and return values, but not compare or add them.
- `comparable` allows `==` and `!=`; map keys need it.
- `cmp.Ordered` (package `cmp`) allows `<`, `>` and friends: all integer, float and string types.

You can write your own with a **type set**, a union of types:

```go
type Number interface {
	~int | ~int64 | ~float64
}

func Double[T Number](x T) T { return x * 2 }
```

The `~` means "any type whose **underlying** type is int", so a `type Celsius float64` qualifies too. Without `~` only `float64` itself does.

## Generic types

Types can have parameters as well. Each method repeats the parameter list on its receiver, without the constraint:

```go
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }
```

Methods cannot have type parameters of their own; only functions and types can.

## Use it sparingly

Most Go code is not generic, and the standard library already has the common helpers: `slices.Max`, `slices.Contains`, `maps.Keys`. Reach for type parameters when you would otherwise copy the same function for several types. If a normal interface (a method set) describes what you need, use that instead.

Two gotchas. The zero value of an unknown `T` is written `var zero T`, since `0` or `nil` are not valid for every `T`. And the `s[:0]` trick that filters "in place" reuses the input's backing array: the caller's slice gets overwritten. Allocate a new slice when the input must stay intact.

## Assignment

In `generics.go`:

- `Filter(s, keep)` returns a **new** slice of the elements for which `keep` is true, in order, and leaves `s` unchanged.
- `Sum(s)` adds up the elements of a slice of any `Number` type (0 for an empty slice). It must also work for named types such as `type Celsius float64`.
- `Max(s)`, for any `cmp.Ordered` element type, returns the largest element and true, or the zero value and false for an empty slice.
- `Set[T comparable]`: make `NewSet` return a usable empty set, and write `Add` (a duplicate does nothing), `Has` and `Len`. The set keeps its values as the keys of a `map[T]struct{}`. `struct{}` is the empty struct type: it takes no memory and says "only the key matters". Its one value is written `struct{}{}`, so adding is `s.items[v] = struct{}{}`, and `Has` uses the comma-ok form from the maps lesson.
