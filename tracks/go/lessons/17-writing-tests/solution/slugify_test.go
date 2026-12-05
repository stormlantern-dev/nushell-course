package slugify

import "testing"

func TestSlugify(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"simple", "Hello World", "hello-world"},
		{"uppercase", "GO", "go"},
		{"punctuation", "Hello, World!", "hello-world"},
		{"run of separators", "a  --  b", "a-b"},
		{"leading separators", "  ...go", "go"},
		{"trailing separators", "go!!", "go"},
		{"digits", "Go 1.27", "go-1-27"},
		{"only separators", " -!- ", ""},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Slugify(tc.in); got != tc.want {
				t.Errorf("Slugify(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
