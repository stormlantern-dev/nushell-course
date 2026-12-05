Functions in Go are **values**. You can store them in variables, pass them as arguments, return them, and keep them in slices and maps. A function's type is its signature:

```go
var op func(int, int) int // nil until assigned
op = func(a, b int) int { return a + b } // a function literal
fmt.Println(op(2, 3))                    // 5
```

Long signatures get a name with a **function type**, which also documents intent:

```go
type IntFunc func(int) int

func Apply(f IntFunc, x int) int { return f(x) }

Apply(func(x int) int { return x * x }, 4) // a literal of the same shape fits
```

The zero value of a function type is `nil`, and calling a nil function panics. Functions can be compared only to `nil`, so they cannot be map keys.

## Closures

A function literal can use the variables around it. It does not copy them; it **captures** them, and they live as long as the function does, even after the enclosing function has returned:

```go
func Sequence(start int) func() int {
	next := start
	return func() int {
		next++ // the same variable on every call
		return next
	}
}

s := Sequence(10)
s() // 11
s() // 12
```

Each call to `Sequence` creates a new `next`, so two sequences do not share state. This is how Go code keeps private state without a class: the closure is the object, the captured variables are its fields.

## The loop-variable story

Before Go 1.22, a `for` loop had **one** variable for all iterations. Closures created in the loop all captured that one variable and, when called later, saw its final value:

```go
var fs []func() int
for i := 0; i < 3; i++ {
	fs = append(fs, func() int { return i })
}
// Go 1.21 and earlier: 3 3 3.  Go 1.22 and later: 0 1 2.
```

The fix was a line that looks pointless, `i := i`, to make a fresh copy per iteration. You will still see it in older code. Since Go 1.22, each iteration has its own variable, so the loop does what it says. The rule depends on the `go` line in `go.mod`, not on the compiler version: a module that says `go 1.21` keeps the old behaviour. This course's modules say `go 1.27`.

Go 1.22 also added ranging over an integer: `for i := range n` counts from 0 to n-1.

One thing closures do not fix: a closure that modifies a captured variable from several goroutines at once is a data race. That comes with concurrency, later in the course.

## Assignment

In `closures.go`:

- `Counter() func() int` returns a function that returns 1, 2, 3, … on successive calls. Every `Counter()` has its own count.
- `Memoize(f IntFunc) IntFunc` returns a function with the same results as `f` that calls `f` only **once per input**, remembering earlier results. Every `Memoize` has its own memory.
- `Compose(f, g IntFunc) IntFunc` returns the function that applies `g` first and then `f`: `x -> f(g(x))`.
- `Multipliers(n int) []IntFunc` returns `n` functions where the i-th (from 0) multiplies its argument by `i`.
