package closures

// IntFunc is a function from int to int.
type IntFunc func(int) int

// Counter returns a function that returns 1 on its first call, 2 on the
// next, and so on. Each Counter() has its own count.
func Counter() func() int {
	return func() int { return 0 }
}

// Memoize returns a function that gives the same results as f, but calls
// f at most once per input: later calls with that input reuse the result.
func Memoize(f IntFunc) IntFunc {
	return f
}

// Compose returns the function x -> f(g(x)): g first, then f.
func Compose(f, g IntFunc) IntFunc {
	return f
}

// Multipliers returns n functions; the i-th (from 0) multiplies its
// argument by i.
func Multipliers(n int) []IntFunc {
	return nil
}
