package closures

// IntFunc is a function from int to int.
type IntFunc func(int) int

// Counter returns a function that returns 1 on its first call, 2 on the
// next, and so on. Each Counter() has its own count.
func Counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

// Memoize returns a function that gives the same results as f, but calls
// f at most once per input: later calls with that input reuse the result.
func Memoize(f IntFunc) IntFunc {
	cache := make(map[int]int)
	return func(x int) int {
		if v, ok := cache[x]; ok {
			return v
		}
		v := f(x)
		cache[x] = v
		return v
	}
}

// Compose returns the function x -> f(g(x)): g first, then f.
func Compose(f, g IntFunc) IntFunc {
	return func(x int) int {
		return f(g(x))
	}
}

// Multipliers returns n functions; the i-th (from 0) multiplies its
// argument by i.
func Multipliers(n int) []IntFunc {
	var fs []IntFunc
	for i := range n {
		fs = append(fs, func(x int) int { return x * i })
	}
	return fs
}
