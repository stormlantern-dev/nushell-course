package slugify

import (
	"strings"
	"unicode"
)

// Slugify, with a bug: every separator character becomes its own "-".
func Slugify(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
