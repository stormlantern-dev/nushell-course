package runes

import (
	"unicode"
	"unicode/utf8"
)

// ReverseString reverses s rune by rune: "héllo" becomes "olléh".
func ReverseString(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// IsPalindrome reports whether the letters of s, ignoring case, read the
// same in both directions. Everything that is not a letter is skipped.
func IsPalindrome(s string) bool {
	var letters []rune
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters = append(letters, unicode.ToLower(r))
		}
	}
	for i, j := 0, len(letters)-1; i < j; i, j = i+1, j-1 {
		if letters[i] != letters[j] {
			return false
		}
	}
	return true
}

// Lengths returns the length of s in bytes and in runes.
func Lengths(s string) (bytes, runes int) {
	return len(s), utf8.RuneCountInString(s)
}
