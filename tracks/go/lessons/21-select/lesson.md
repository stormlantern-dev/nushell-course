A goroutine that receives from one channel waits for that channel only. **`select`** waits on several channel operations at once and runs the first one that can proceed:

```go
select {
case msg := <-inbox:
	handle(msg)
case out <- next:
	sent++
case <-quit:
	return
}
```

If several cases are ready, `select` picks one **at random**, so no channel starves the others; do not rely on case order for priority. If none is ready, it blocks until one is. An empty `select {}` blocks forever.

## default: do not wait

With a `default` case, `select` never blocks: if no other case is ready right now, `default` runs. That gives you a non-blocking send or receive:

```go
select {
case job := <-jobs:
	run(job)
default:
	// nothing waiting; do something else
}
```

Use it sparingly. A loop around a `select` with `default` is a busy loop that burns CPU while it waits.

## Timeouts

`time.After(d)` returns a channel that receives once, after `d`. Put it in a `select` next to the real work and you have a timeout:

```go
select {
case res := <-results:
	return res, nil
case <-time.After(2 * time.Second):
	return Result{}, ErrTimeout
}
```

A gotcha hides here. If `results` is unbuffered and the timeout wins, the goroutine that later tries to send its result blocks forever: nobody will ever receive. That is a **goroutine leak**, memory that is never freed. Give such a channel a buffer of 1, so the one send always succeeds and the goroutine can end.

## Done channels

Goroutines do not stop from the outside; there is no `kill`. A goroutine stops because it *decides* to, and the usual signal is a **done channel**: a `chan struct{}` that is never sent on, only closed. A receive from a closed channel succeeds immediately, for every receiver at once, so one `close(done)` is a broadcast:

```go
done := make(chan struct{})
defer close(done) // when we return, every worker learns it

go func() {
	select {
	case v := <-c:
		// ... send it on, also inside a select with <-done
	case <-done:
		return // nobody needs us any more
	}
}()
```

`struct{}` takes no memory and says "this carries no data". The next lesson but one shows `context.Context`, the standard library's packaged form of a done channel.

## Assignment

In `selects.go`:

- `TryReceive(c <-chan int) (int, bool)` returns a ready value and `true` without blocking, or `0, false` when nothing is ready or `c` is closed and empty.
- `WithTimeout(f func() int, d time.Duration) (int, error)` runs `f` in a goroutine and returns its result and `nil`, or `0, ErrTimeout` if `f` has not returned after `d`. The goroutine running `f` must be able to finish after `WithTimeout` gave up.
- `FirstOf(chans ...<-chan string) string` returns the first value that arrives on any of the channels (`""` for no channels). Start a goroutine per channel; when `FirstOf` returns, all of them must stop, including those whose channel never delivers.

The check counts goroutines to find ones left behind.
