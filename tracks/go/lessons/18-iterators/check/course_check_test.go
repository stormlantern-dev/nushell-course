package iterators

import (
	"fmt"
	"iter"
	"slices"
	"testing"
)

// first collects at most limit values from seq, so that an iterator that
// never ends cannot hang the test. A panic (such as the one Go raises when
// an iterator calls yield after it returned false) becomes an error.
// The sequence is made by mk, inside the recover, since building it may
// panic too.
func first[T any](mk func() iter.Seq[T], limit int) (got []T, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	for v := range mk() {
		got = append(got, v)
		if len(got) == limit {
			break
		}
	}
	return got, nil
}

// check reports a failure unless first(mk, limit) gives want without a
// panic. desc describes what was ranged over.
func check[T comparable](t *testing.T, desc string, mk func() iter.Seq[T], limit int, want []T) {
	t.Helper()
	got, err := first(mk, limit)
	switch {
	case err != nil:
		t.Errorf("%s panicked: %v", desc, err)
	case !slices.Equal(got, want):
		format := "%s yields %v, want %v"
		if _, ok := any(got).([]string); ok {
			format = "%s yields %q, want %q"
		}
		t.Errorf(format, desc, got, want)
	}
}

// guard passes on the values of an endless seq, but panics after 1000 of
// them, so that code that tries to read all of it fails instead of hanging.
func guard[T any](seq iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		n := 0
		for v := range seq {
			if n++; n > 1000 {
				panic("read more than 1000 values from an endless sequence")
			}
			if !yield(v) {
				return
			}
		}
	}
}

// naturals yields 1, 2, 3, ... and counts how many values were asked for.
func naturals(pulled *int) iter.Seq[int] {
	return guard(func(yield func(int) bool) {
		for i := 1; ; i++ {
			*pulled = i
			if !yield(i) {
				return
			}
		}
	})
}

func TestCountdown(t *testing.T) {
	check(t, "Countdown(3)", func() iter.Seq[int] { return Countdown(3) }, 100, []int{3, 2, 1})
	check(t, "Countdown(1)", func() iter.Seq[int] { return Countdown(1) }, 100, []int{1})
	check(t, "Countdown(0)", func() iter.Seq[int] { return Countdown(0) }, 100, nil)
	check(t, "Countdown(-2)", func() iter.Seq[int] { return Countdown(-2) }, 100, nil)
	check(t, "a loop over Countdown(10) that breaks after 3 values", func() iter.Seq[int] { return Countdown(10) }, 3, []int{10, 9, 8})
}

func TestFibonacci(t *testing.T) {
	check(t, "a loop over Fibonacci() that breaks after 12 values", Fibonacci, 12,
		[]int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55, 89})
}

func nonEmpty(s string) bool { return s != "" }

func TestFilter(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	check(t, "Filter(1..7, even)", func() iter.Seq[int] { return Filter(slices.Values([]int{1, 2, 3, 4, 5, 6, 7}), even) }, 100, []int{2, 4, 6})
	check(t, "a loop over Filter(Fibonacci(), even) that breaks after 5 values",
		func() iter.Seq[int] { return Filter(guard(Fibonacci()), even) }, 5, []int{0, 2, 8, 34, 144})
	check(t, "Filter([go, \"\", iter], non-empty)",
		func() iter.Seq[string] { return Filter(slices.Values([]string{"go", "", "iter"}), nonEmpty) }, 100, []string{"go", "iter"})
}

func TestTake(t *testing.T) {
	check(t, "Take(Fibonacci(), 6)", func() iter.Seq[int] { return Take(guard(Fibonacci()), 6) }, 100, []int{0, 1, 1, 2, 3, 5})
	check(t, "Take(Countdown(2), 5)", func() iter.Seq[int] { return Take(Countdown(2), 5) }, 100, []int{2, 1})
	check(t, "Take(Fibonacci(), 0)", func() iter.Seq[int] { return Take(guard(Fibonacci()), 0) }, 100, nil)
	check(t, "a loop over Take(Countdown(9), 5) that breaks after 2 values", func() iter.Seq[int] { return Take(Countdown(9), 5) }, 2, []int{9, 8})
	check(t, "Take([a b c], 2)", func() iter.Seq[string] { return Take(slices.Values([]string{"a", "b", "c"}), 2) }, 100, []string{"a", "b"})

	for _, n := range []int{3, 0} {
		pulled := 0
		if _, err := first(func() iter.Seq[int] { return Take(naturals(&pulled), n) }, 100); err != nil {
			t.Errorf("Take(1, 2, 3, ..., %d) panicked: %v", n, err)
		} else if pulled != n {
			t.Errorf("Take(1, 2, 3, ..., %d) read %d value(s) from its input, want %d (stop right after the last one you need)", n, pulled, n)
		}
	}
}
