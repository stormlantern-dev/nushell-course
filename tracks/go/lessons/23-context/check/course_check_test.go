package worker

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"testing"
	"time"
)

type outcome struct {
	results []int
	err     error
}

// start runs Process in a goroutine and returns where its outcome arrives.
func start(ctx context.Context, jobs <-chan int) <-chan outcome {
	done := make(chan outcome, 1)
	go func() {
		r, err := Process(ctx, jobs)
		done <- outcome{r, err}
	}()
	return done
}

// wait returns Process's outcome, or fails the test if it does not return
// within a generous time.
func wait(t *testing.T, call string, done <-chan outcome) outcome {
	t.Helper()
	select {
	case o := <-done:
		return o
	case <-time.After(5 * time.Second):
		t.Fatalf("%s did not return; does it watch ctx.Done() while it waits for a job?", call)
		return outcome{}
	}
}

// send sends n on jobs, or fails the test if Process does not take it.
func send(t *testing.T, jobs chan<- int, n int) {
	t.Helper()
	select {
	case jobs <- n:
	case <-time.After(5 * time.Second):
		t.Fatalf("Process did not receive job %d", n)
	}
}

func TestProcessAllJobs(t *testing.T) {
	cases := []struct{ jobs, want []int }{
		{[]int{}, nil},
		{[]int{1, 2, 3}, []int{2, 4, 6}},
		{[]int{5, -1, 0}, []int{10, -2, 0}},
	}
	for _, tc := range cases {
		jobs := make(chan int, len(tc.jobs))
		for _, j := range tc.jobs {
			jobs <- j
		}
		close(jobs)
		o := wait(t, "Process(background, closed jobs)", start(context.Background(), jobs))
		if !slices.Equal(o.results, tc.want) || o.err != nil {
			t.Errorf("Process(background, jobs %v then closed) = %v, %v, want %v, <nil>", tc.jobs, o.results, o.err, tc.want)
		}
	}
}

func TestProcessCancelledBefore(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// A job is waiting, but ctx is already cancelled. select alone would
	// pick either case at random, so try it a number of times.
	for range 20 {
		jobs := make(chan int, 1)
		jobs <- 7
		o := wait(t, "Process(cancelled ctx, jobs)", start(ctx, jobs))
		if len(o.results) != 0 || !errors.Is(o.err, context.Canceled) {
			t.Fatalf("Process(cancelled ctx, one job waiting) = %v, %v, want [], context.Canceled", o.results, o.err)
		}
	}
}

func TestProcessCancelledAfterThree(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	jobs := make(chan int) // unbuffered: each send returns once Process has the job
	done := start(ctx, jobs)
	for _, j := range []int{1, 2, 3} {
		send(t, jobs, j)
	}
	cancel() // jobs stays open: only ctx can make Process return
	o := wait(t, "Process(ctx cancelled after 3 jobs)", done)
	if want := []int{2, 4, 6}; !slices.Equal(o.results, want) || !errors.Is(o.err, context.Canceled) {
		t.Errorf("Process(ctx cancelled after jobs 1, 2, 3) = %v, %v, want %v, context.Canceled", o.results, o.err, want)
	}
}

func TestProcessDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	jobs := make(chan int) // never sent on, never closed
	o := wait(t, "Process(ctx with 20ms timeout)", start(ctx, jobs))
	if len(o.results) != 0 || !errors.Is(o.err, context.DeadlineExceeded) {
		t.Errorf("Process(ctx with 20ms timeout, no jobs) = %v, %v, want [], context.DeadlineExceeded", o.results, o.err)
	}
}

func TestSumWithin(t *testing.T) {
	got, err := SumWithin(context.Background(), []int{1, 2, 3, 4}, 10*time.Second)
	if got != 20 || err != nil {
		t.Errorf("SumWithin(background, [1 2 3 4], 10s) = %d, %v, want 20, <nil>", got, err)
	}
	got, err = SumWithin(context.Background(), nil, 10*time.Second)
	if got != 0 || err != nil {
		t.Errorf("SumWithin(background, [], 10s) = %d, %v, want 0, <nil>", got, err)
	}
}

// settles waits until no more than n goroutines are running.
func settles(n int) bool {
	deadline := time.Now().Add(3 * time.Second)
	for runtime.NumGoroutine() > n {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
	return true
}

func TestSumWithinGivesUp(t *testing.T) {
	before := runtime.NumGoroutine()
	got, err := SumWithin(context.Background(), []int{1, 2, 3}, 0)
	if got != 0 || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("SumWithin(background, [1 2 3], 0) = %d, %v, want 0, context.DeadlineExceeded", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err = SumWithin(ctx, []int{1, 2, 3}, 10*time.Second)
	if got != 0 || !errors.Is(err, context.Canceled) {
		t.Errorf("SumWithin(cancelled ctx, [1 2 3], 10s) = %d, %v, want 0, context.Canceled", got, err)
	}
	if !settles(before) {
		t.Errorf("SumWithin: the goroutine that sends nums is still blocked after SumWithin gave up; let it watch ctx.Done() too")
	}
}
