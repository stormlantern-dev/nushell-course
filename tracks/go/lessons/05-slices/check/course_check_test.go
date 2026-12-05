package sliceops

import (
	"slices"
	"testing"
)

func TestReverse(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 2, 3}, []int{3, 2, 1}},
		{[]int{1, 2, 3, 4}, []int{4, 3, 2, 1}},
		{[]int{7}, []int{7}},
		{[]int{}, []int{}},
	}
	for _, tc := range cases {
		in := slices.Clone(tc.in)
		got := Reverse(in)
		if !slices.Equal(got, tc.want) {
			t.Errorf("Reverse(%v) = %v, want %v", tc.in, got, tc.want)
		}
		if !slices.Equal(in, tc.in) {
			t.Errorf("Reverse(%v) changed its input to %v", tc.in, in)
			continue
		}
		if len(got) > 0 {
			got[0] = -100
			if !slices.Equal(in, tc.in) {
				t.Errorf("Reverse(%v) returned a slice that shares the input's array: writing to the result changed the input to %v", tc.in, in)
			}
		}
	}
}

func TestEvens(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{[]int{-4, -3, 0, 7}, []int{-4, 0}},
		{[]int{1, 3, 5}, []int{}},
		{[]int{}, []int{}},
	}
	for _, tc := range cases {
		in := slices.Clone(tc.in)
		if got := Evens(in); !slices.Equal(got, tc.want) {
			t.Errorf("Evens(%v) = %v, want %v", tc.in, got, tc.want)
		}
		if !slices.Equal(in, tc.in) {
			t.Errorf("Evens(%v) changed its input to %v", tc.in, in)
		}
	}
}

func TestChunk(t *testing.T) {
	cases := []struct {
		in   []int
		n    int
		want [][]int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, [][]int{{1, 2}, {3, 4}, {5}}},
		{[]int{1, 2, 3, 4, 5, 6}, 3, [][]int{{1, 2, 3}, {4, 5, 6}}},
		{[]int{1, 2, 3}, 1, [][]int{{1}, {2}, {3}}},
		{[]int{1, 2}, 5, [][]int{{1, 2}}},
		{[]int{}, 3, [][]int{}},
	}
	for _, tc := range cases {
		got := Chunk(slices.Clone(tc.in), tc.n)
		if !slices.EqualFunc(got, tc.want, slices.Equal[[]int]) {
			t.Errorf("Chunk(%v, %d) = %v, want %v", tc.in, tc.n, got, tc.want)
		}
	}
}
