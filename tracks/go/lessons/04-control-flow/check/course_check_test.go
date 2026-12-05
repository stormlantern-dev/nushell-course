package controlflow

import (
	"slices"
	"testing"
)

func TestFizzBuzz(t *testing.T) {
	cases := []struct {
		n    int
		want []string
	}{
		{1, []string{"1"}},
		{5, []string{"1", "2", "Fizz", "4", "Buzz"}},
		{15, []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}},
		{0, []string{}},
		{-3, []string{}},
	}
	for _, tc := range cases {
		if got := FizzBuzz(tc.n); !slices.Equal(got, tc.want) {
			t.Errorf("FizzBuzz(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
	if got := FizzBuzz(30); len(got) != 30 || got[29] != "FizzBuzz" {
		t.Errorf("FizzBuzz(30) = %q, want 30 strings ending in \"FizzBuzz\"", got)
	}
}

func TestGrade(t *testing.T) {
	cases := []struct {
		score int
		want  string
	}{
		{100, "A"}, {95, "A"}, {90, "A"}, {89, "B"}, {80, "B"}, {79, "C"}, {70, "C"},
		{69, "D"}, {60, "D"}, {59, "F"}, {0, "F"}, {-1, "invalid"}, {101, "invalid"},
	}
	for _, tc := range cases {
		if got := Grade(tc.score); got != tc.want {
			t.Errorf("Grade(%d) = %q, want %q", tc.score, got, tc.want)
		}
	}
}

func TestDayKind(t *testing.T) {
	cases := []struct{ day, want string }{
		{"Saturday", "weekend"}, {"Sunday", "weekend"},
		{"Monday", "weekday"}, {"Tuesday", "weekday"}, {"Wednesday", "weekday"},
		{"Thursday", "weekday"}, {"Friday", "weekday"},
		{"Funday", "unknown"}, {"", "unknown"}, {"saturday", "unknown"},
	}
	for _, tc := range cases {
		if got := DayKind(tc.day); got != tc.want {
			t.Errorf("DayKind(%q) = %q, want %q", tc.day, got, tc.want)
		}
	}
}
