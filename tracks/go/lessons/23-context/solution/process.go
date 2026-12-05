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
	var results []int
	for {
		if err := ctx.Err(); err != nil {
			return results, err
		}
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		case job, ok := <-jobs:
			if !ok {
				return results, nil
			}
			results = append(results, job*2)
		}
	}
}

// SumWithin sends nums, from a goroutine of its own, to Process with a
// context that ends after limit (or when ctx ends), and returns the sum of
// Process's results and its error. The sending goroutine must stop when
// Process gives up.
func SumWithin(ctx context.Context, nums []int, limit time.Duration) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for _, n := range nums {
			select {
			case jobs <- n:
			case <-ctx.Done():
				return
			}
		}
	}()

	results, err := Process(ctx, jobs)
	sum := 0
	for _, r := range results {
		sum += r
	}
	return sum, err
}
