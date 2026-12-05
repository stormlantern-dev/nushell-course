package goroutines

// ParallelSum returns the sum of nums. It splits nums into parts
// contiguous chunks and sums each chunk in its own goroutine. A parts
// below 1 counts as 1; more parts than numbers is allowed (some chunks
// are then empty, or you use fewer goroutines).
func ParallelSum(nums []int, parts int) int {
	return 0
}

// Apply returns a new slice with f(n) for every n in nums, in the same
// order. Each call of f runs in its own goroutine, so all calls run at
// the same time.
func Apply(nums []int, f func(int) int) []int {
	return nil
}
