An **array** has a fixed length that is part of its type: `[3]int` and `[4]int` are different types. Arrays are values; assigning or passing one copies every element. You rarely use them directly.

What you use instead is a **slice**, `[]int`: a small header that points into an array and holds a **length** (the elements you can use) and a **capacity** (the room in the array from the slice's start).

```go
s := []int{10, 20, 30}  // literal: len 3, cap 3
z := make([]int, 3)     // [0 0 0]
b := make([]int, 0, 10) // len 0, cap 10: room to grow
fmt.Println(len(s), cap(s), s[0], s[len(s)-1])
```

`append` adds elements and **returns** the slice to use from then on. If the capacity is full, it allocates a bigger array, copies the elements over, and returns a slice of the new array; the old slice still points at the old one. So always assign the result back:

```go
s = append(s, 40)       // right
s = append(s, other...) // append all of another slice
append(s, 50)           // compile error: the result is not used
```

**Slicing**, `s[lo:hi]`, makes a new header over the **same** array: the elements from `lo` up to, not including, `hi`. Either bound can be left out (`s[:2]`, `s[1:]`). Nothing is copied, which makes slicing cheap, and leads to the gotcha:

```go
a := []int{1, 2, 3, 4}
b := a[1:3]      // [2 3]
b[0] = 99        // a is now [1 99 3 4]
b = append(b, 7) // b has spare capacity: this writes a[3], a is [1 99 3 7]
```

A function that receives a slice can change the caller's elements the same way: the header is copied, the array is not. When you need a slice of your own, allocate one and `copy` into it:

```go
c := make([]int, len(a))
copy(c, a) // copies min(len(c), len(a)) elements
```

(`slices.Clone(a)` does both in one call.)

The zero value of a slice is **nil**: length 0, no array. A nil slice works with `len`, `range` and `append`, so this is the idiomatic way to build a result:

```go
var out []int
for _, v := range s {
	if v > 0 {
		out = append(out, v)
	}
}
```

Most code does not care whether a slice is nil or empty (`[]int{}`); a few things do, for example `encoding/json` writes `null` for nil and `[]` for empty. Compare with `len(s) == 0`, not `s == nil`.

`range` over a slice gives the index and a **copy** of each element; assigning to `v` does not change the slice, assigning to `s[i]` does.

The `slices` package has helpers such as `slices.Contains`, `slices.Index`, `slices.Sort` and `slices.Reverse` (which reverses in place). The built-in `min` and `max` work on numbers. In this lesson, write the loops yourself.

## Assignment

In `sliceops.go`:

- `Reverse(s []int) []int` returns a **new** slice with the elements of `s` in reverse order. `s` must not change, and changing the result must not change `s`.
- `Evens(s []int) []int` returns the even elements of `s`, in their order, in a new slice; `s` must not change. (A tempting shortcut, `out := s[:0]`, reuses the array of `s` and overwrites the caller's data.)
- `Chunk(s []int, n int) [][]int` splits `s` into consecutive pieces of `n` elements; the last piece may be shorter. `Chunk([]int{1, 2, 3, 4, 5}, 2)` is `[[1 2] [3 4] [5]]`. An empty `s` gives no pieces. `n` is always at least 1. The pieces may share the array of `s`.
