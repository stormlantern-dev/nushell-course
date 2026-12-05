package channels

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// collect receives from c until it is closed. It fails the test if c is
// nil or is not closed within a generous time.
func collect(t *testing.T, call string, c <-chan int) []int {
	t.Helper()
	if c == nil {
		t.Fatalf("%s returned a nil channel", call)
	}
	got := []int{}
	timeout := time.After(5 * time.Second)
	for {
		select {
		case n, ok := <-c:
			if !ok {
				return got
			}
			got = append(got, n)
		case <-timeout:
			t.Fatalf("%s: channel not closed after receiving %v; does the sender close it?", call, got)
		}
	}
}

// source is a closed, buffered channel holding nums: an input that does
// not depend on Generate.
func source(nums ...int) <-chan int {
	c := make(chan int, len(nums))
	for _, n := range nums {
		c <- n
	}
	close(c)
	return c
}

func TestGenerate(t *testing.T) {
	cases := [][]int{{}, {7}, {1, 2, 3}, {5, -1, 5, 0}}
	for _, nums := range cases {
		call := "Generate" + fmtInts(nums)
		if got := collect(t, call, Generate(nums...)); !slices.Equal(got, nums) {
			t.Errorf("%s delivered %v, want %v", call, got, nums)
		}
	}
}

func TestSquare(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{}, []int{}},
		{[]int{3}, []int{9}},
		{[]int{1, 2, 3, -4}, []int{1, 4, 9, 16}},
	}
	for _, tc := range cases {
		call := "Square(channel of " + fmtInts(tc.in) + ")"
		if got := collect(t, call, Square(source(tc.in...))); !slices.Equal(got, tc.want) {
			t.Errorf("%s delivered %v, want %v", call, got, tc.want)
		}
	}
}

func TestPipeline(t *testing.T) {
	got := collect(t, "Square(Square(Generate(1, 2, 3)))", Square(Square(Generate(1, 2, 3))))
	if want := []int{1, 16, 81}; !slices.Equal(got, want) {
		t.Errorf("Square(Square(Generate(1, 2, 3))) delivered %v, want %v", got, want)
	}
}

func TestMerge(t *testing.T) {
	cases := []struct {
		ins  [][]int
		want []int
	}{
		{nil, []int{}},
		{[][]int{{}}, []int{}},
		{[][]int{{1, 2, 3}}, []int{1, 2, 3}},
		{[][]int{{1, 3, 5}, {2, 4}}, []int{1, 2, 3, 4, 5}},
		{[][]int{{10}, {}, {30, 20}, {40}}, []int{10, 20, 30, 40}},
		{[][]int{{1, 1}, {1}}, []int{1, 1, 1}},
	}
	for _, tc := range cases {
		var cs []<-chan int
		desc := ""
		for i, in := range tc.ins {
			cs = append(cs, source(in...))
			if i > 0 {
				desc += ", "
			}
			desc += fmtInts(in)
		}
		call := "Merge()"
		if len(tc.ins) > 0 {
			call = "Merge(channels of " + desc + ")"
		}
		got := collect(t, call, Merge(cs...))
		slices.Sort(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s delivered %v (sorted), want %v", call, got, tc.want)
		}
	}
}

func TestFanOutFanIn(t *testing.T) {
	in := Generate(1, 2, 3, 4, 5, 6)
	got := collect(t, "Merge(Square(in), Square(in), Square(in))", Merge(Square(in), Square(in), Square(in)))
	slices.Sort(got)
	if want := []int{1, 4, 9, 16, 25, 36}; !slices.Equal(got, want) {
		t.Errorf("Merge(Square(in), Square(in), Square(in)) with in = Generate(1..6) delivered %v (sorted), want %v", got, want)
	}
}

func fmtInts(nums []int) string {
	s := fmt.Sprint(nums) // "[1 2 3]"
	return "(" + strings.ReplaceAll(s[1:len(s)-1], " ", ", ") + ")"
}
