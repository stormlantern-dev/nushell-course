package pointers

// Swap exchanges the values a and b point to.
func Swap(a, b *int) {
	*a, *b = *b, *a
}
