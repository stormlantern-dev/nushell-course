`for range` works on slices, maps, strings, channels and integers. Since Go 1.23 it also works on **functions** of a particular shape, which is how you write your own iterators:

```go
func Evens(limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; i < limit; i += 2 {
			if !yield(i) {
				return
			}
		}
	}
}

for n := range Evens(10) {
	fmt.Println(n) // 0 2 4 6 8
}
```

`iter.Seq[V]` (package `iter`) is just a name for `func(yield func(V) bool)`. The iterator calls `yield` once per value; the compiler turns the **loop body** into that `yield` function. There is no `Next()` method, no `hasNext`, no hidden state object: the iterator is an ordinary function that pushes values to the loop.

## yield's result

`yield` returns **false** when the loop is done with values: it hit a `break`, a `return`, or a panic. The iterator must then stop and return; it may not call `yield` again. If it does, the program panics with "range function continued iteration after function for loop body returned false". So every call is written as:

```go
if !yield(v) {
	return
}
```

This contract is what makes **infinite** iterators safe. A sequence that never ends is fine, because the loop that ranges over it decides when to stop, and the iterator obeys. Cleanup inside the iterator, such as a deferred `f.Close()`, runs as soon as the consumer breaks, because the iterator then returns.

## Two values: iter.Seq2

`iter.Seq2[K, V]` is `func(yield func(K, V) bool)`, for pairs: `for k, v := range seq2`. The standard library returns both kinds:

- `slices.All(s)` yields index and value (`Seq2`), `slices.Values(s)` only the values (`Seq`).
- `maps.Keys(m)`, `maps.Values(m)` and `maps.All(m)` iterate over a map.
- `slices.Collect(seq)` gathers a `Seq` into a slice; `slices.Sorted(seq)` gathers and sorts.

```go
names := slices.Collect(maps.Keys(ages)) // []string, in random order
```

## Composing

Iterators combine like Unix pipes. A function that takes an `iter.Seq` and returns a new one wraps the original: it ranges over the input and yields what it wants to pass on. Nothing runs until someone ranges over the result, and each value flows through the whole chain before the next one is produced, so `Filter` over an infinite sequence followed by "take the first five" does a finite amount of work:

```go
func Double(seq iter.Seq[int]) iter.Seq[int] {
	return func(yield func(int) bool) {
		for v := range seq {
			if !yield(v * 2) {
				return
			}
		}
	}
}
```

Note the `return` again: when the outer loop stops, `yield` returns false, and returning from the inner `for v := range seq` loop in turn tells `seq` to stop.

## Assignment

In `iterators.go`, every iterator must stop as soon as `yield` returns false:

- `Countdown(n int) iter.Seq[int]` yields `n`, `n-1`, …, `1`, and nothing for `n <= 0`.
- `Fibonacci() iter.Seq[int]` yields `0, 1, 1, 2, 3, 5, 8, …` without end.
- `Filter(seq, keep)` yields the values of `seq` for which `keep` is true.
- `Take(seq, n)` yields the first `n` values of `seq` (fewer if it has fewer). After the n-th value it stops **without reading another** from `seq`; for `n <= 0` it reads none.
