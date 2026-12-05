package mutex

// SafeCounter counts occurrences of keys. All its methods are safe to
// call from many goroutines at once.
type SafeCounter struct {
	// Add the fields you need.
}

// NewSafeCounter returns an empty counter, ready to use.
func NewSafeCounter() *SafeCounter {
	return &SafeCounter{}
}

// Inc adds one to key's count.
func (c *SafeCounter) Inc(key string) {
}

// Value returns key's count; 0 for a key never counted.
func (c *SafeCounter) Value(key string) int {
	return 0
}

// Snapshot returns a copy of all counts. Changing the copy does not
// change the counter, and the counter may keep changing while the
// caller reads the copy.
func (c *SafeCounter) Snapshot() map[string]int {
	return nil
}
