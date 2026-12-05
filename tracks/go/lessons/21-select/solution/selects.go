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
	select {
	case v, ok := <-c:
		return v, ok
	default:
		return 0, false
	}
}

// WithTimeout runs f in a goroutine and returns its result, or 0 and
// ErrTimeout if f has not returned after d. The goroutine running f must
// not block forever once WithTimeout has given up on it.
func WithTimeout(f func() int, d time.Duration) (int, error) {
	result := make(chan int, 1)
	go func() { result <- f() }()
	select {
	case v := <-result:
		return v, nil
	case <-time.After(d):
		return 0, ErrTimeout
	}
}

// FirstOf returns the first value received from any of chans, or "" if
// there are no channels. No goroutine it starts may stay blocked after it
// returns.
func FirstOf(chans ...<-chan string) string {
	if len(chans) == 0 {
		return ""
	}
	out := make(chan string)
	done := make(chan struct{})
	defer close(done)
	for _, c := range chans {
		go func() {
			select {
			case v := <-c:
				select {
				case out <- v:
				case <-done:
				}
			case <-done:
			}
		}()
	}
	return <-out
}
