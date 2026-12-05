package pointers

import (
	"slices"
	"testing"
)

func TestSwap(t *testing.T) {
	cases := []struct{ x, y int }{{1, 2}, {-5, 7}, {3, 3}, {0, 42}}
	for _, tc := range cases {
		x, y := tc.x, tc.y
		Swap(&x, &y)
		if x != tc.y || y != tc.x {
			t.Errorf("Swap(&x, &y) with x=%d, y=%d gives x=%d, y=%d, want x=%d, y=%d", tc.x, tc.y, x, y, tc.y, tc.x)
		}
	}
}

func TestStack(t *testing.T) {
	var s Stack
	if n := s.Len(); n != 0 {
		t.Errorf("Len() of a new stack = %d, want 0", n)
	}
	if v, ok := s.Pop(); v != 0 || ok {
		t.Errorf("Pop() on a new stack = %d, %v, want 0, false", v, ok)
	}
	for _, v := range []int{1, 2, 3} {
		s.Push(v)
	}
	if n := s.Len(); n != 3 {
		t.Errorf("after Push(1), Push(2), Push(3): Len() = %d, want 3", n)
	}
	for _, want := range []int{3, 2} {
		if v, ok := s.Pop(); v != want || !ok {
			t.Errorf("after Push(1), Push(2), Push(3): Pop() = %d, %v, want %d, true", v, ok, want)
		}
	}
	s.Push(9)
	for _, want := range []int{9, 1} {
		if v, ok := s.Pop(); v != want || !ok {
			t.Errorf("after Push(9): Pop() = %d, %v, want %d, true", v, ok, want)
		}
	}
	if v, ok := s.Pop(); v != 0 || ok {
		t.Errorf("Pop() on an emptied stack = %d, %v, want 0, false", v, ok)
	}
	if n := s.Len(); n != 0 {
		t.Errorf("Len() of an emptied stack = %d, want 0", n)
	}
}

func TestList(t *testing.T) {
	cases := [][]int{{1}, {1, 2, 3}, {5, -1, 5, 0}, {}}
	for _, values := range cases {
		var l List
		for _, v := range values {
			l.Append(v)
		}
		if got := l.Values(); !slices.Equal(got, values) {
			t.Errorf("Values() after appending %v = %v, want %v", values, got, values)
		}
	}
}
