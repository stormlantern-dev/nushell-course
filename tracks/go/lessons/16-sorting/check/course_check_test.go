package sorting

import (
	"slices"
	"testing"
)

func players() []Player {
	return []Player{
		{"Cleo", 70}, {"Ada", 95}, {"Bo", 70}, {"Dan", 82}, {"Eve", 95}, {"Al", 70},
	}
}

func TestLeaderboard(t *testing.T) {
	in := players()
	want := []Player{
		{"Ada", 95}, {"Eve", 95}, {"Dan", 82}, {"Al", 70}, {"Bo", 70}, {"Cleo", 70},
	}
	if got := Leaderboard(in); !slices.Equal(got, want) {
		t.Errorf("Leaderboard(%v) = %v, want %v", players(), got, want)
	}
	if !slices.Equal(in, players()) {
		t.Errorf("Leaderboard changed its input to %v, want it left as %v", in, players())
	}
	if got := Leaderboard(nil); len(got) != 0 {
		t.Errorf("Leaderboard(nil) = %v, want []", got)
	}
}

func TestRank(t *testing.T) {
	cases := []struct {
		name string
		want int
	}{{"Ada", 1}, {"Eve", 2}, {"Dan", 3}, {"Al", 4}, {"Cleo", 6}, {"Zed", 0}}
	for _, tc := range cases {
		if got := Rank(players(), tc.name); got != tc.want {
			t.Errorf("Rank(%v, %q) = %d, want %d", players(), tc.name, got, tc.want)
		}
	}
}

var fruit = []string{
	"pear", "fig", "apple", "kiwi", "banana", "plum", "date", "lime", "cherry", "yam",
	"melon", "grape", "lemon", "peach", "mango", "nut", "olive", "guava", "quince", "papaya",
	"orange", "pea", "bean", "corn", "rice", "oat", "rye", "leek",
}

func TestByLength(t *testing.T) {
	in := slices.Clone(fruit)
	want := []string{
		"fig", "yam", "nut", "pea", "oat", "rye",
		"pear", "kiwi", "plum", "date", "lime", "bean", "corn", "rice", "leek",
		"apple", "melon", "grape", "lemon", "peach", "mango", "olive", "guava",
		"banana", "cherry", "quince", "papaya", "orange",
	}
	if got := ByLength(in); !slices.Equal(got, want) {
		t.Errorf("ByLength(%q) = %q, want %q (words of equal length in their original order)", fruit, got, want)
	}
	if !slices.Equal(in, fruit) {
		t.Errorf("ByLength changed its input to %q, want it left as %q", in, fruit)
	}
	small := []string{"ccc", "a", "bb", "b"}
	if got, want := ByLength(small), []string{"a", "b", "bb", "ccc"}; !slices.Equal(got, want) {
		t.Errorf("ByLength(%q) = %q, want %q", small, got, want)
	}
}

func TestSortedKeys(t *testing.T) {
	m := map[string]int{"pear": 3, "apple": 1, "fig": 7, "banana": 2, "cherry": 0}
	if got, want := SortedKeys(m), []string{"apple", "banana", "cherry", "fig", "pear"}; !slices.Equal(got, want) {
		t.Errorf("SortedKeys(%v) = %q, want %q", m, got, want)
	}
	if got := SortedKeys(map[string]int{}); len(got) != 0 {
		t.Errorf("SortedKeys(map[]) = %q, want []", got)
	}
}
