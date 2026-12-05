package slugify

import (
	"strings"
	"unicode"
)

// Slugify, with a bug: a separator at the end leaves a trailing "-".
func Slugify(s string) string {
	var b strings.Builder
	gap := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			gap = false
			b.WriteRune(unicode.ToLower(r))
		} else if !gap && b.Len() > 0 {
			b.WriteByte('-')
			gap = true
		}
	}
	return b.String()
}
