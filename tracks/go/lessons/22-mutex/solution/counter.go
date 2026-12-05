package mutex

import (
	"maps"
	"sync"
)

// SafeCounter counts occurrences of keys. All its methods are safe to
// call from many goroutines at once.
type SafeCounter struct {
	mu     sync.RWMutex
	counts map[string]int
}

// NewSafeCounter returns an empty counter, ready to use.
func NewSafeCounter() *SafeCounter {
	return &SafeCounter{counts: make(map[string]int)}
}

// Inc adds one to key's count.
func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[key]++
}

// Value returns key's count; 0 for a key never counted.
func (c *SafeCounter) Value(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.counts[key]
}

// Snapshot returns a copy of all counts. Changing the copy does not
// change the counter, and the counter may keep changing while the
// caller reads the copy.
func (c *SafeCounter) Snapshot() map[string]int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return maps.Clone(c.counts)
}
