package runes

import "testing"

func TestReverseString(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "olleh"},
		{"héllo", "olléh"},
		{"Hello, 世界", "界世 ,olleH"},
		{"ab🙂cd", "dc🙂ba"},
		{"a", "a"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := ReverseString(tc.in); got != tc.want {
			t.Errorf("ReverseString(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"racecar", true},
		{"A man, a plan, a canal: Panama", true},
		{"Was it a car or a cat I saw?", true},
		{"Never odd or even", true},
		{"été", true},
		{"Été", true},
		{"1a2b3c", false},
		{"x1y2z", false},
		{"a1b2A", true},
		{"12345", true},
		{"", true},
		{"Go", false},
		{"héllo", false},
		{"hello olleh!", true},
	}
	for _, tc := range cases {
		if got := IsPalindrome(tc.in); got != tc.want {
			t.Errorf("IsPalindrome(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestLengths(t *testing.T) {
	cases := []struct {
		in           string
		bytes, runes int
	}{
		{"hello", 5, 5},
		{"héllo", 6, 5},
		{"世界", 6, 2},
		{"🙂", 4, 1},
		{"", 0, 0},
	}
	for _, tc := range cases {
		if b, r := Lengths(tc.in); b != tc.bytes || r != tc.runes {
			t.Errorf("Lengths(%q) = %d, %d, want %d, %d", tc.in, b, r, tc.bytes, tc.runes)
		}
	}
}
