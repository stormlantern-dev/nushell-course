package variables

import (
	"math"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	cases := []struct {
		c    int
		want float64
	}{{0, 32}, {100, 212}, {21, 69.8}, {-40, -40}, {37, 98.6}}
	for _, tc := range cases {
		if got := CelsiusToFahrenheit(tc.c); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("CelsiusToFahrenheit(%d) = %v, want %v", tc.c, got, tc.want)
		}
	}
}

func TestDescribe(t *testing.T) {
	if got, want := Describe("Ada", 36), "Ada is 36 years old"; got != want {
		t.Errorf("Describe(\"Ada\", 36) = %q, want %q", got, want)
	}
	if got, want := Describe("Ken", 8), "Ken is 8 years old"; got != want {
		t.Errorf("Describe(\"Ken\", 8) = %q, want %q", got, want)
	}
}

func TestBoilingPoint(t *testing.T) {
	if BoilingPointC != 100 {
		t.Errorf("BoilingPointC = %v, want 100", BoilingPointC)
	}
}
