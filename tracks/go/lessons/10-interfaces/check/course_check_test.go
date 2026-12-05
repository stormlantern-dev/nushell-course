package interfaces

import (
	"fmt"
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestShapes(t *testing.T) {
	cases := []struct {
		s           Shape
		area, perim float64
		str         string
	}{
		{Circle{Radius: 1}, math.Pi, 2 * math.Pi, "circle with radius 1"},
		{Circle{Radius: 2}, 4 * math.Pi, 4 * math.Pi, "circle with radius 2"},
		{Circle{Radius: 1.5}, 2.25 * math.Pi, 3 * math.Pi, "circle with radius 1.5"},
		{Square{Side: 3}, 9, 12, "square with side 3"},
		{Square{Side: 0.5}, 0.25, 2, "square with side 0.5"},
	}
	for _, tc := range cases {
		name := fmt.Sprintf("%#v", tc.s)
		if got := tc.s.Area(); !near(got, tc.area) {
			t.Errorf("%s.Area() = %v, want %v", name, got, tc.area)
		}
		if got := tc.s.Perimeter(); !near(got, tc.perim) {
			t.Errorf("%s.Perimeter() = %v, want %v", name, got, tc.perim)
		}
		if got := fmt.Sprint(tc.s); got != tc.str {
			t.Errorf("fmt.Sprint(%s) = %q, want %q", name, got, tc.str)
		}
	}
}

func TestTotalArea(t *testing.T) {
	cases := []struct {
		desc   string
		shapes []Shape
		want   float64
	}{
		{"[square 2, square 3]", []Shape{Square{Side: 2}, Square{Side: 3}}, 13},
		{"[circle 1, square 1]", []Shape{Circle{Radius: 1}, Square{Side: 1}}, math.Pi + 1},
		{"[circle 2]", []Shape{Circle{Radius: 2}}, 4 * math.Pi},
		{"[]", nil, 0},
	}
	for _, tc := range cases {
		if got := TotalArea(tc.shapes); !near(got, tc.want) {
			t.Errorf("TotalArea(%s) = %v, want %v", tc.desc, got, tc.want)
		}
	}
}

type color string

func (c color) String() string { return "the color " + string(c) }

func TestDescribe(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{nil, "nothing"},
		{42, "int 42"},
		{-7, "int -7"},
		{"hi", `string "hi"`},
		{"", `string ""`},
		{Circle{Radius: 2}, "shape with area 12.57"},
		{Square{Side: 3}, "shape with area 9.00"},
		{color("red"), "the color red"},
		{3.5, "other: float64"},
		{true, "other: bool"},
		{[]int{1}, "other: []int"},
	}
	for _, tc := range cases {
		if got := Describe(tc.v); got != tc.want {
			t.Errorf("Describe(%#v) = %q, want %q", tc.v, got, tc.want)
		}
	}
}
