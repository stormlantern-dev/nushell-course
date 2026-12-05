package goroutines

import "sync"

// ParallelSum returns the sum of nums. It splits nums into parts
// contiguous chunks and sums each chunk in its own goroutine. A parts
// below 1 counts as 1; more parts than numbers is allowed (some chunks
// are then empty, or you use fewer goroutines).
func ParallelSum(nums []int, parts int) int {
	if parts < 1 {
		parts = 1
	}
	partial := make([]int, parts)
	var wg sync.WaitGroup
	for i := range parts {
		lo, hi := i*len(nums)/parts, (i+1)*len(nums)/parts
		wg.Go(func() {
			for _, n := range nums[lo:hi] {
				partial[i] += n
			}
		})
	}
	wg.Wait()
	total := 0
	for _, p := range partial {
		total += p
	}
	return total
}

// Apply returns a new slice with f(n) for every n in nums, in the same
// order. Each call of f runs in its own goroutine, so all calls run at
// the same time.
func Apply(nums []int, f func(int) int) []int {
	out := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Go(func() {
			out[i] = f(n)
		})
	}
	wg.Wait()
	return out
}
