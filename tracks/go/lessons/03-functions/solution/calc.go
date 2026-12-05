package functions

// Divmod returns the quotient and remainder of a / b (Go's / and %).
func Divmod(a, b int) (q, r int) {
	q = a / b
	r = a % b
	return
}

// MinMax returns the smallest and largest of nums, and ok true.
// With no arguments it returns 0, 0, false.
func MinMax(nums ...int) (lo, hi int, ok bool) {
	if len(nums) == 0 {
		return 0, 0, false
	}
	lo, hi = nums[0], nums[0]
	for _, n := range nums[1:] {
		if n < lo {
			lo = n
		}
		if n > hi {
			hi = n
		}
	}
	return lo, hi, true
}

// Apply returns a new slice with f applied to each element of nums.
func Apply(nums []int, f func(int) int) []int {
	out := make([]int, 0, len(nums))
	for _, n := range nums {
		out = append(out, f(n))
	}
	return out
}
