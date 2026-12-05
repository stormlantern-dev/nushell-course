`defer` schedules a function call to run when the surrounding function **returns**, however it returns: normally, early, or by panicking. It is Go's answer to `finally` and to destructors, and it keeps cleanup next to the code that needs it:

```go
f, err := os.Open(path)
if err != nil {
	return err
}
defer f.Close() // runs when this function returns
// ... use f, with as many returns as you like
```

Three rules to know:

- Deferred calls run in **reverse order** (last in, first out), like a stack. Open a, b, c and they close c, b, a.
- The **arguments** of a deferred call are evaluated immediately, at the `defer` line; only the call waits. `defer fmt.Println(i)` prints the value `i` had then. A deferred closure, `defer func() { fmt.Println(i) }()`, reads `i` when it runs.
- Defers run when the **function** returns, not at the end of a loop iteration or block. A `defer` inside a loop over 10,000 files keeps 10,000 files open; move the loop body into its own function.

A deferred closure can also change the function's **named results** after the `return` statement has set them. That is the one place where named results are essential:

```go
func write() (err error) {
	f := create()
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr // report a failed Close too
		}
	}()
	return f.Write(data)
}
```

## panic and recover

`panic` stops normal execution: the function's deferred calls run, then its caller's, all the way up the goroutine's stack. If nothing stops it, the program crashes with the panic value and a stack trace. The runtime panics on programmer errors: an index out of range, a nil map write, an integer divided by zero.

Panics are **not** Go's exceptions. Expected failures (a missing file, bad input) are `error` values. Panic means "this cannot happen" or "the program is broken".

`recover()` stops a panic and returns its value (or nil when there is none). It only works when called **directly by a deferred function**; anywhere else it returns nil and does nothing. The pattern turns a panic into an error at a boundary, such as an HTTP server that must not die because one handler has a bug:

```go
func run(job func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("job failed: %v", r)
		}
	}()
	job()
	return nil
}
```

The panic value has type `any`: often a string or an `error` (runtime panics are errors). Use a type assertion, `r.(error)`, to tell them apart. Recover only panics you understand; hiding a real bug makes it harder to find.

## Assignment

In `defer.go`:

- `OpenAll(names []string) (log []string)` appends `open <name>` for each name, then `work`, and returns. Use `defer` so that `close <name>` is appended for each name, in reverse order, after `work`: the result for `a`, `b` is `open a`, `open b`, `work`, `close b`, `close a`.
- `SafeDivide(a, b int) (q int, err error)` returns `a / b`, `nil`. When `b` is 0, let the division panic and **recover** it: return 0 and an error `safe divide: <panic value>`, i.e. `safe divide: runtime error: integer divide by zero`.
- `Safely(f func()) (err error)` calls `f` and returns nil, or, if `f` panics, an error `recovered: <panic value>`. When the panic value is an `error`, wrap it with `%w` so `errors.Is` finds it.
