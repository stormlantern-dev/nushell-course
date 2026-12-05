package mapops

import (
	"maps"
	"testing"
)

func TestWordCount(t *testing.T) {
	cases := []struct {
		text string
		want map[string]int
	}{
		{"Go go GO stop", map[string]int{"go": 3, "stop": 1}},
		{"the cat and the hat", map[string]int{"the": 2, "cat": 1, "and": 1, "hat": 1}},
		{"  spaces\tand\ttabs\nand   newlines ", map[string]int{"spaces": 1, "and": 2, "tabs": 1, "newlines": 1}},
		{"Hi! hi hi!", map[string]int{"hi!": 2, "hi": 1}},
		{"", map[string]int{}},
		{" \n\t ", map[string]int{}},
	}
	for _, tc := range cases {
		got := WordCount(tc.text)
		if got == nil && len(tc.want) == 0 {
			t.Errorf("WordCount(%q) = nil, want an empty map, made with make or a literal", tc.text)
			continue
		}
		if got == nil || !maps.Equal(got, tc.want) {
			t.Errorf("WordCount(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestMostCommon(t *testing.T) {
	cases := []struct {
		counts map[string]int
		word   string
		n      int
	}{
		{map[string]int{"go": 3, "stop": 1}, "go", 3},
		{map[string]int{"b": 2, "a": 2, "c": 1}, "a", 2},
		{map[string]int{"pear": 4, "fig": 4, "kiwi": 4, "apple": 1}, "fig", 4},
		{map[string]int{"only": 1}, "only", 1},
		{map[string]int{}, "", 0},
	}
	for _, tc := range cases {
		// Map order changes from run to run: try several times.
		for range 20 {
			if w, n := MostCommon(tc.counts); w != tc.word || n != tc.n {
				t.Errorf("MostCommon(%v) = %q, %d, want %q, %d", tc.counts, w, n, tc.word, tc.n)
				break
			}
		}
	}
}

func TestMerge(t *testing.T) {
	cases := []struct{ a, b, want map[string]int }{
		{map[string]int{"x": 1, "y": 2}, map[string]int{"y": 3}, map[string]int{"x": 1, "y": 5}},
		{map[string]int{"go": 1}, map[string]int{"rust": 2}, map[string]int{"go": 1, "rust": 2}},
		{map[string]int{}, map[string]int{"z": 9}, map[string]int{"z": 9}},
		{map[string]int{}, map[string]int{}, map[string]int{}},
	}
	for _, tc := range cases {
		a, b := maps.Clone(tc.a), maps.Clone(tc.b)
		got := Merge(a, b)
		if got == nil || !maps.Equal(got, tc.want) {
			t.Errorf("Merge(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
		if !maps.Equal(a, tc.a) || !maps.Equal(b, tc.b) {
			t.Errorf("Merge(%v, %v) changed its inputs to %v and %v", tc.a, tc.b, a, b)
		}
	}
}
