package mapops

import "strings"

// WordCount counts the whitespace-separated words in text, in lowercase.
// It always returns a non-nil map.
func WordCount(text string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(text) {
		counts[strings.ToLower(w)]++
	}
	return counts
}

// MostCommon returns the word with the highest count; on a tie, the
// alphabetically first. An empty map gives "", 0.
func MostCommon(counts map[string]int) (word string, n int) {
	for w, c := range counts {
		if word == "" || c > n || (c == n && w < word) {
			word, n = w, c
		}
	}
	return word, n
}

// Merge returns a new map with the counts of a and b added up.
// It does not modify a or b.
func Merge(a, b map[string]int) map[string]int {
	out := make(map[string]int, len(a)+len(b))
	for w, c := range a {
		out[w] += c
	}
	for w, c := range b {
		out[w] += c
	}
	return out
}
