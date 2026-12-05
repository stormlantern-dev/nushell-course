package sliceops

// Reverse returns a new slice with the elements of s in reverse order.
// It does not modify s.
func Reverse(s []int) []int {
	out := make([]int, len(s))
	for i, v := range s {
		out[len(s)-1-i] = v
	}
	return out
}

// Evens returns the even elements of s, in order, in a new slice.
// It does not modify s.
func Evens(s []int) []int {
	var out []int
	for _, v := range s {
		if v%2 == 0 {
			out = append(out, v)
		}
	}
	return out
}

// Chunk splits s into consecutive pieces of n elements (n >= 1); the last
// piece may be shorter.
func Chunk(s []int, n int) [][]int {
	var out [][]int
	for i := 0; i < len(s); i += n {
		out = append(out, s[i:min(i+n, len(s))])
	}
	return out
}
