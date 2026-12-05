package generics

import (
	"slices"
	"testing"
)

type Celsius float64

func TestFilter(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6}
	even := func(n int) bool { return n%2 == 0 }
	if got, want := Filter(nums, even), []int{2, 4, 6}; !slices.Equal(got, want) {
		t.Errorf("Filter([1 2 3 4 5 6], even) = %v, want %v", got, want)
	}
	if want := []int{1, 2, 3, 4, 5, 6}; !slices.Equal(nums, want) {
		t.Errorf("Filter changed its input to %v, want it left as %v", nums, want)
	}
	words := []string{"go", "", "gopher", ""}
	if got, want := Filter(words, func(s string) bool { return s != "" }), []string{"go", "gopher"}; !slices.Equal(got, want) {
		t.Errorf("Filter(%q, non-empty) = %q, want %q", words, got, want)
	}
	if got := Filter([]int{1, 3}, even); len(got) != 0 {
		t.Errorf("Filter([1 3], even) = %v, want []", got)
	}
}

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3, 4}); got != 10 {
		t.Errorf("Sum([1 2 3 4]) = %v, want 10", got)
	}
	if got := Sum([]float64{0.5, 0.25, 1}); got != 1.75 {
		t.Errorf("Sum([0.5 0.25 1]) = %v, want 1.75", got)
	}
	if got := Sum([]int64{1 << 40, 1}); got != 1<<40+1 {
		t.Errorf("Sum([]int64{1<<40, 1}) = %v, want %v", got, int64(1<<40+1))
	}
	if got := Sum([]Celsius{20.5, -0.5}); got != 20 {
		t.Errorf("Sum([]Celsius{20.5, -0.5}) = %v, want 20", got)
	}
	if got := Sum([]int{}); got != 0 {
		t.Errorf("Sum([]) = %v, want 0", got)
	}
}

func TestMax(t *testing.T) {
	if got, ok := Max([]int{3, 9, 2, 9, 1}); got != 9 || !ok {
		t.Errorf("Max([3 9 2 9 1]) = %v, %v, want 9, true", got, ok)
	}
	if got, ok := Max([]float64{-3.5, -1.25, -2}); got != -1.25 || !ok {
		t.Errorf("Max([-3.5 -1.25 -2]) = %v, %v, want -1.25, true", got, ok)
	}
	if got, ok := Max([]string{"apple", "pear", "fig"}); got != "pear" || !ok {
		t.Errorf("Max([apple pear fig]) = %q, %v, want \"pear\", true", got, ok)
	}
	if got, ok := Max([]int{-7}); got != -7 || !ok {
		t.Errorf("Max([-7]) = %v, %v, want -7, true", got, ok)
	}
	if got, ok := Max([]int{}); got != 0 || ok {
		t.Errorf("Max([]) = %v, %v, want 0, false", got, ok)
	}
}

func TestSet(t *testing.T) {
	s := NewSet[string]()
	if s.Len() != 0 || s.Has("go") {
		t.Errorf("NewSet[string](): Len() = %d, Has(\"go\") = %v, want 0, false", s.Len(), s.Has("go"))
	}
	for _, w := range []string{"go", "rust", "go", "zig", "rust"} {
		s.Add(w)
	}
	if got := s.Len(); got != 3 {
		t.Errorf("after adding go rust go zig rust: Len() = %d, want 3", got)
	}
	for _, w := range []string{"go", "rust", "zig"} {
		if !s.Has(w) {
			t.Errorf("after adding go rust go zig rust: Has(%q) = false, want true", w)
		}
	}
	if s.Has("java") {
		t.Errorf("after adding go rust go zig rust: Has(\"java\") = true, want false")
	}

	n := NewSet[int]()
	n.Add(0)
	n.Add(42)
	n.Add(0)
	if n.Len() != 2 || !n.Has(0) || !n.Has(42) || n.Has(7) {
		t.Errorf("NewSet[int]() after Add(0), Add(42), Add(0): Len() = %d, Has(0) = %v, Has(42) = %v, Has(7) = %v, want 2, true, true, false",
			n.Len(), n.Has(0), n.Has(42), n.Has(7))
	}
}
