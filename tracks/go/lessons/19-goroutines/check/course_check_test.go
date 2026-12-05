package goroutines

import (
	"slices"
	"sync"
	"testing"
	"time"
)

func seq(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i + 1
	}
	return s
}

func TestParallelSum(t *testing.T) {
	cases := []struct {
		nums  []int
		parts int
		want  int
	}{
		{nil, 4, 0},
		{[]int{}, 1, 0},
		{[]int{7}, 1, 7},
		{[]int{7}, 5, 7},
		{[]int{1, 2, 3}, 0, 6},
		{[]int{1, 2, 3}, -2, 6},
		{[]int{1, 2, 3, 4}, 2, 10},
		{[]int{1, 2, 3, 4, 5}, 2, 15},
		{[]int{1, 2, 3, 4, 5}, 3, 15},
		{[]int{1, 2, 3, 4, 5}, 10, 15},
		{[]int{-5, 10, -3, 8}, 3, 10},
		{seq(1000), 1, 500500},
		{seq(1000), 7, 500500},
		{seq(1000), 64, 500500},
		{seq(1001), 1000, 501501},
	}
	for _, tc := range cases {
		nums := slices.Clone(tc.nums)
		if got := ParallelSum(nums, tc.parts); got != tc.want {
			t.Errorf("ParallelSum(%d numbers, parts %d) = %d, want %d", len(tc.nums), tc.parts, got, tc.want)
		}
		if !slices.Equal(nums, tc.nums) {
			t.Errorf("ParallelSum(%d numbers, parts %d) changed its input", len(tc.nums), tc.parts)
		}
	}
}

func TestApply(t *testing.T) {
	double := func(n int) int { return 2 * n }
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{}, []int{}},
		{[]int{1}, []int{2}},
		{[]int{3, 1, 2}, []int{6, 2, 4}},
		{seq(5), []int{2, 4, 6, 8, 10}},
	}
	for _, tc := range cases {
		if got := Apply(tc.nums, double); !slices.Equal(got, tc.want) || got == nil {
			t.Errorf("Apply(%v, double) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}

// Every call of f waits until all calls have started. That only finishes
// when the calls run at the same time, in separate goroutines.
func TestApplyRunsConcurrently(t *testing.T) {
	const n = 20
	var mu sync.Mutex
	started := 0
	all := make(chan struct{})
	giveUp := make(chan struct{})
	timer := time.AfterFunc(5*time.Second, func() { close(giveUp) })
	defer timer.Stop()
	f := func(x int) int {
		mu.Lock()
		started++
		if started == n {
			close(all)
		}
		mu.Unlock()
		select {
		case <-all:
			return x + 1
		case <-giveUp:
			return -1
		}
	}
	got := Apply(seq(n), f)
	want := make([]int, n)
	for i := range want {
		want[i] = i + 2
	}
	if !slices.Equal(got, want) {
		t.Errorf("Apply(1..%d, f) = %v, want %v: are the calls of f running in their own goroutines at the same time?", n, got, want)
	}
}
