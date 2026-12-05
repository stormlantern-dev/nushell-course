package iterators

import "iter"

// Countdown yields n, n-1, ..., 1. For n <= 0 it yields nothing.
func Countdown(n int) iter.Seq[int] {
	return func(yield func(int) bool) {}
}

// Fibonacci yields the Fibonacci numbers 0, 1, 1, 2, 3, 5, 8, ... without
// end. The loop that ranges over it decides when to stop.
func Fibonacci() iter.Seq[int] {
	return func(yield func(int) bool) {}
}

// Filter yields the values of seq for which keep returns true.
func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {}
}

// Take yields the first n values of seq (fewer if seq has fewer). After
// the n-th value it stops without asking seq for another.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {}
}
