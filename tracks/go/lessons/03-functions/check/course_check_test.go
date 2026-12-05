package functions

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestDivmod(t *testing.T) {
	cases := []struct{ a, b, q, r int }{
		{17, 5, 3, 2}, {10, 2, 5, 0}, {3, 7, 0, 3}, {-7, 2, -3, -1}, {7, -2, -3, 1},
	}
	for _, tc := range cases {
		if q, r := Divmod(tc.a, tc.b); q != tc.q || r != tc.r {
			t.Errorf("Divmod(%d, %d) = %d, %d, want %d, %d", tc.a, tc.b, q, r, tc.q, tc.r)
		}
	}
}

func args(nums []int) string {
	s := make([]string, len(nums))
	for i, n := range nums {
		s[i] = fmt.Sprint(n)
	}
	return strings.Join(s, ", ")
}

func TestMinMax(t *testing.T) {
	cases := []struct {
		nums   []int
		lo, hi int
		ok     bool
	}{
		{[]int{3, 1, 4, 1, 5, 9, 2, 6}, 1, 9, true},
		{[]int{42}, 42, 42, true},
		{[]int{-3, -8, -1}, -8, -1, true},
		{[]int{7, 7}, 7, 7, true},
		{nil, 0, 0, false},
	}
	for _, tc := range cases {
		lo, hi, ok := MinMax(tc.nums...)
		if lo != tc.lo || hi != tc.hi || ok != tc.ok {
			t.Errorf("MinMax(%s) = %d, %d, %v, want %d, %d, %v", args(tc.nums), lo, hi, ok, tc.lo, tc.hi, tc.ok)
		}
	}
}

func TestApply(t *testing.T) {
	cases := []struct {
		name     string
		f        func(int) int
		in, want []int
	}{
		{"double", func(n int) int { return n * 2 }, []int{1, 2, 3}, []int{2, 4, 6}},
		{"square", func(n int) int { return n * n }, []int{-3, 0, 4}, []int{9, 0, 16}},
		{"negate", func(n int) int { return -n }, []int{5}, []int{-5}},
		{"double", func(n int) int { return n * 2 }, []int{}, []int{}},
	}
	for _, tc := range cases {
		in := slices.Clone(tc.in)
		got := Apply(in, tc.f)
		if !slices.Equal(got, tc.want) {
			t.Errorf("Apply(%v, %s) = %v, want %v", tc.in, tc.name, got, tc.want)
		}
		if !slices.Equal(in, tc.in) {
			t.Errorf("Apply(%v, %s) changed its input to %v", tc.in, tc.name, in)
		}
	}
}
