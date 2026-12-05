A **goroutine** is a function running concurrently with the rest of your program. You start one by putting `go` in front of a call:

```go
go fetch(url) // returns at once; fetch runs on its own
```

Goroutines are not OS threads. The Go runtime multiplexes them onto a few threads, and each starts with a stack of a few kilobytes that grows as needed, so a program can run hundreds of thousands of them. How many run *in parallel* is set by `GOMAXPROCS`, which defaults to the number of CPUs the process may use (`runtime.GOMAXPROCS(0)` reports it). In this browser Linux that is 1: your goroutines still run concurrently, they just take turns.

`go` gives you no handle and no result. When `main` returns, the program ends, whatever goroutines are still running. So you need a way to **wait**. The standard tool is `sync.WaitGroup`, a counter: `Add` raises it, `Done` lowers it, `Wait` blocks until it is zero. Since Go 1.25, `wg.Go(f)` does all three for you: it adds one, runs `f` in a new goroutine and calls `Done` when `f` returns.

```go
var wg sync.WaitGroup
for _, url := range urls {
	wg.Go(func() {
		fetch(url)
	})
}
wg.Wait() // every fetch has finished
```

The older form, which you will see in most existing code, is `wg.Add(1)` before the `go` statement and `defer wg.Done()` inside the goroutine. Call `Add` *before* starting the goroutine, never inside it, or `Wait` may run before the counter went up.

Since Go 1.22 every loop iteration has its own `url` variable, so the closure above sees the right value. In older code you will find `url := url` lines that worked around the old, shared loop variable.

## Data races

Goroutines share memory. When two of them access the same variable at the same time and at least one writes, that is a **data race**, and the result is undefined: `total += n` from ten goroutines loses updates, because read, add and write are separate steps that interleave.

```go
total := 0
for _, n := range nums {
	wg.Go(func() { total += n }) // RACE: wrong totals, sometimes
}
```

The simplest fix is to not share: give each goroutine **its own slot** to write to, for example `results[i]` in a slice you made beforehand. Different elements of a slice are different variables, so writing them from different goroutines is safe. After `wg.Wait()` the main goroutine may read all of them: `Wait` guarantees it sees everything the goroutines wrote. Later lessons show the other tools: channels and mutexes.

`go test -race` and `go run -race` find races while the program runs. The race detector needs cgo, which this browser Linux does not have; on your own machine, use it on every concurrent test.

## Assignment

In `parallel.go`:

- `ParallelSum(nums []int, parts int) int` splits `nums` into `parts` contiguous chunks, sums each chunk in its own goroutine and returns the total. Each goroutine writes only its own partial sum. A `parts` below 1 counts as 1, more parts than numbers must work, and an empty or nil `nums` sums to 0. Do not change `nums`.
- `Apply(nums []int, f func(int) int) []int` returns a new slice (not nil, also for no numbers) with `f(n)` for each `n`, in order. Every call of `f` runs in its own goroutine. The check makes each call wait until all of them have started, so calling `f` one after another does not pass.

Use `sync.WaitGroup`; `wg.Go` keeps it short.
