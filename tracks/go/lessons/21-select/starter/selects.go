package selects

import (
	"errors"
	"time"
)

// ErrTimeout is returned by WithTimeout when f takes too long.
var ErrTimeout = errors.New("timed out")

// TryReceive receives from c without blocking: it returns the value and
// true if one is ready, and 0, false if not (or if c is closed and
// empty).
func TryReceive(c <-chan int) (int, bool) {
	return 0, false
}

// WithTimeout runs f in a goroutine and returns its result, or 0 and
// ErrTimeout if f has not returned after d. The goroutine running f must
// not block forever once WithTimeout has given up on it.
func WithTimeout(f func() int, d time.Duration) (int, error) {
	return 0, nil
}

// FirstOf returns the first value received from any of chans, or "" if
// there are no channels. No goroutine it starts may stay blocked after it
// returns.
func FirstOf(chans ...<-chan string) string {
	return ""
}
