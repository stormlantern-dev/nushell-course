package mapops

// WordCount counts the whitespace-separated words in text, in lowercase.
// It always returns a non-nil map.
func WordCount(text string) map[string]int {
	return nil
}

// MostCommon returns the word with the highest count; on a tie, the
// alphabetically first. An empty map gives "", 0.
func MostCommon(counts map[string]int) (word string, n int) {
	return "", 0
}

// Merge returns a new map with the counts of a and b added up.
// It does not modify a or b.
func Merge(a, b map[string]int) map[string]int {
	return nil
}
