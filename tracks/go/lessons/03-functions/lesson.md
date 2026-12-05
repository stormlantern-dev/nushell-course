A function lists its parameters with the type **after** the name, and its result type after the parameter list. Consecutive parameters of the same type can share it:

```go
func add(a, b int) int {
	return a + b
}
```

**Multiple results** are Go's everyday tool, not a trick. A function that can fail returns its value plus an `error` (or an `ok bool`) as the last result, and the caller unpacks them:

```go
n, err := strconv.Atoi("42")
q, _ := divide(7, 2) // _ discards a result you do not need
```

Go has no exceptions for ordinary failures, no tuples and no out-parameters: this is how a function tells you more than one thing. You cannot drop a result by accident either: using a two-result call where one value is expected is a compile error.

**Named results** are variables, declared at the top of the function and set to their zero values. A bare `return` returns their current values:

```go
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}
```

Names document what each result means: `(q, r int)` says more than `(int, int)`. Keep bare returns to short functions; in long ones they hide what comes back.

A **variadic** parameter, `...T`, must be the last one. Inside the function it is a `[]T`. Callers pass any number of values, or spread an existing slice with `...`:

```go
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

sum()        // 0: nums is empty
sum(1, 2, 3) // 6
s := []int{4, 5}
sum(s...)    // 9
```

`fmt.Println(a ...any)` is variadic; that is why it takes any number of arguments.

Functions are **values**. You can store them in variables, pass them and return them; the type of a function is its signature, such as `func(int) int`. A function literal can use (capture) the variables around it:

```go
factor := 3
times := func(n int) int { return n * factor }
fmt.Println(times(14)) // 42
```

Arguments are always **passed by value**: the function gets a copy. (A copied slice or map still refers to the same data; the slices lesson explains why.)

One detail for the assignment: integer `/` truncates toward zero and `%` takes the sign of the left operand, so `-7 / 2` is `-3` and `-7 % 2` is `-1`.

## Assignment

In `calc.go`:

- `Divmod(a, b int) (q, r int)` returns the quotient and remainder of `a` divided by `b`, using Go's `/` and `%`. `Divmod(17, 5)` is `3, 2`; `Divmod(-7, 2)` is `-3, -1`. `b` is never 0.
- `MinMax(nums ...int) (lo, hi int, ok bool)` returns the smallest and the largest of its arguments, and `ok` true. With no arguments there is no answer: return `0, 0, false`.
- `Apply(nums []int, f func(int) int) []int` returns a new slice with `f` applied to each element, in order: with `double := func(n int) int { return n * 2 }`, `Apply([]int{1, 2, 3}, double)` is `[2 4 6]`. It must not change `nums`. Build the result the way lesson 5 explains: start with `var out []int` (an empty slice) and add each value with `out = append(out, v)`.
