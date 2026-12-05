package generics

import "cmp"

// Number is any type whose underlying type is int, int64 or float64.
type Number interface {
	~int | ~int64 | ~float64
}

// Filter returns a new slice with the elements of s for which keep returns
// true, in order. It does not change s.
func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Sum adds up the elements of s. The sum of an empty slice is 0.
func Sum[T Number](s []T) T {
	var total T
	for _, v := range s {
		total += v
	}
	return total
}

// Max returns the largest element of s and true, or the zero value and
// false if s is empty.
func Max[T cmp.Ordered](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	best := s[0]
	for _, v := range s[1:] {
		if v > best {
			best = v
		}
	}
	return best, true
}

// Set is a set of comparable values. Make one with NewSet.
type Set[T comparable] struct {
	items map[T]struct{}
}

// NewSet returns an empty set, ready to use.
func NewSet[T comparable]() *Set[T] {
	return &Set[T]{items: make(map[T]struct{})}
}

// Add puts v in the set. Adding a value that is already there does nothing.
func (s *Set[T]) Add(v T) {
	s.items[v] = struct{}{}
}

// Has reports whether v is in the set.
func (s *Set[T]) Has(v T) bool {
	_, ok := s.items[v]
	return ok
}

// Len returns the number of values in the set.
func (s *Set[T]) Len() int {
	return len(s.items)
}
