A request comes in, your handler starts a database query and two API calls, and then the client hangs up. All that work should stop. The standard library's answer is **`context.Context`**: a value you pass down the call chain that carries a cancellation signal, an optional deadline, and (sparingly) request-scoped values.

```go
func Fetch(ctx context.Context, url string) ([]byte, error)
```

Conventions you will see everywhere: `ctx` is the **first parameter**, it is called `ctx`, you pass it on to everything you call that accepts one, and you never store it in a struct. A function that takes a `ctx` promises to return soon after it is cancelled.

## Making contexts

You start from a root, `context.Background()` (in `main`, in tests), and derive children:

```go
ctx, cancel := context.WithCancel(parent)
defer cancel()

ctx, cancel := context.WithTimeout(parent, 2*time.Second)
defer cancel()
```

Cancelling a parent cancels all its children, never the other way round. `WithTimeout` (and `WithDeadline`) cancel by themselves when the time is up. Always call `cancel`, also when the work finished normally: it releases the timer and the link to the parent. `go vet` warns when you lose it.

## Watching for cancellation

`ctx.Done()` returns a channel that is closed when the context ends: the done channel from the `select` lesson, packaged. `ctx.Err()` then says why: `context.Canceled` or `context.DeadlineExceeded` (it is `nil` while the context is live). A worker waits on its real work *and* on `Done`:

```go
for {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case msg := <-inbox:
		handle(msg)
	}
}
```

Return `ctx.Err()` itself, not an error of your own: callers compare with `errors.Is(err, context.Canceled)`.

One gotcha: when both cases of a `select` are ready, Go picks one at random. A worker whose context is already cancelled may still take a job now and then. If that matters, check `ctx.Err()` at the top of each iteration, before you `select`.

Cancellation is cooperative. Nothing stops a goroutine from the outside; `ctx` only *tells* it to stop. A goroutine that blocks on a channel send without also watching `ctx.Done()` will not hear it and leaks. The same holds for helper goroutines you start yourself: hand them the `ctx` too.

`context.WithValue` attaches values such as a request ID. Use it only for data that crosses API boundaries, never for ordinary parameters.

## Assignment

In `process.go`:

- `Process(ctx context.Context, jobs <-chan int) ([]int, error)` receives jobs and collects `job * 2` for each, in order. When `jobs` is closed it returns the results and `nil`. When `ctx` ends first, it returns the results so far and `ctx.Err()`, even if `jobs` stays open. It checks `ctx` before each receive: with a cancelled `ctx` it takes no job, even one that is waiting.
- `SumWithin(ctx context.Context, nums []int, limit time.Duration) (int, error)` derives a context that ends after `limit`, sends `nums` to `Process` from a goroutine of its own (closing the channel when done), and returns the sum of the results (the doubled values: `[1 2 3 4]` gives 20) and `Process`'s error. The sending goroutine must stop when `Process` gives up.

The tests cancel at known moments, synchronised with channels, and count goroutines to find any left behind.
