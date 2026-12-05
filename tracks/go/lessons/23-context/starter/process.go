package worker

import (
	"context"
	"time"
)

// Process receives jobs and returns job*2 for each, in the order received.
// It returns the results and nil once jobs is closed. If ctx is cancelled
// (or its deadline passes) first, it returns the results so far and
// ctx.Err(). It checks ctx before every receive, so with a cancelled ctx it
// takes no more jobs, even when one is waiting.
func Process(ctx context.Context, jobs <-chan int) ([]int, error) {
	return nil, nil
}

// SumWithin sends nums, from a goroutine of its own, to Process with a
// context that ends after limit (or when ctx ends), and returns the sum of
// Process's results and its error. The sending goroutine must stop when
// Process gives up.
func SumWithin(ctx context.Context, nums []int, limit time.Duration) (int, error) {
	return 0, nil
}
