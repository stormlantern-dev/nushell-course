Go's motto for concurrency: *do not communicate by sharing memory; share memory by communicating.* A **channel** is a typed pipe between goroutines:

```go
c := make(chan int) // unbuffered
go func() { c <- 42 }() // send
n := <-c                // receive: 42
```

On an **unbuffered** channel a send blocks until another goroutine receives, and a receive blocks until another goroutine sends: the two meet, so the channel also *synchronises* them. A **buffered** channel, `make(chan int, 3)`, holds up to 3 values: sends block only when the buffer is full, receives only when it is empty. Buffers smooth out bursts; they do not fix a design that deadlocks without them.

If every goroutine is blocked, the runtime stops the program with `fatal error: all goroutines are asleep - deadlock!`. A send or receive on a `nil` channel blocks forever.

## Closing and ranging

`close(c)` says "no more values". Receivers still get what is buffered; after that a receive returns the zero value at once, and the two-value form tells you: `v, ok := <-c` gives `ok == false`. A `for range` loop over a channel receives until it is closed:

```go
for n := range c {
	fmt.Println(n)
}
```

The rule that keeps this safe: **the sender closes, never the receiver**, and only when it is sure nothing more will be sent. Sending on a closed channel panics, and so does closing it twice. With one sender, `defer close(out)` in that goroutine is all you need. With several senders, none of them can tell it is the last, so a separate goroutine waits for all of them (a `sync.WaitGroup`) and closes.

Channel types can carry a direction: `chan<- int` may only be sent on, `<-chan int` only received from. A function that returns `<-chan int` keeps the sending, and therefore the closing, to itself.

## Pipelines

Put those together and you get a **pipeline**: stages connected by channels, each a goroutine that receives from upstream, works, and sends downstream. Every stage has the same shape:

```go
func Double(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- 2 * n
		}
	}()
	return out
}
```

The function returns immediately; the work happens as values flow. When the first stage closes its output, each `range` downstream ends, each stage closes its own output, and the end of the stream travels down the pipe.

**Fan-out** means several goroutines receiving from the same channel, which shares the work between them; **fan-in** merges several channels into one. After a fan-in the order of values depends on scheduling, so code (and tests) that use it must not rely on order.

## Assignment

In `pipeline.go`, each function returns at once and does its work in goroutines; every returned channel is closed when its values are done:

- `Generate(nums ...int) <-chan int` delivers `nums` in order.
- `Square(in <-chan int) <-chan int` delivers `n*n` for every `n` from `in`, in order, and closes when `in` is closed.
- `Merge(cs ...<-chan int) <-chan int` delivers every value from all of `cs` in any order, and closes once all of them are closed. `Merge()` with no channels returns a channel that is closed straight away.

The check also runs a fan-out: three `Square` stages reading the same `Generate` channel, merged back into one.
