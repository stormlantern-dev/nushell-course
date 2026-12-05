package slugify

import (
	"strings"
	"unicode"
)

// Slugify turns a title into a URL slug: letters are lowercased, letters
// and digits are kept, every run of other characters becomes a single "-",
// and the result never starts or ends with "-".
//
//	Slugify("Hello, World!")  == "hello-world"
//	Slugify("  Go 1.27 is out ") == "go-1-27-is-out"
func Slugify(s string) string {
	var b strings.Builder
	gap := false // a separator was seen since the last letter or digit
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if gap && b.Len() > 0 {
				b.WriteByte('-')
			}
			gap = false
			b.WriteRune(unicode.ToLower(r))
		} else {
			gap = true
		}
	}
	return b.String()
}
