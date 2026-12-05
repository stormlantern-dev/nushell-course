package selects

import (
	"errors"
	"runtime"
	"testing"
	"time"
)

// settles waits until no more than n goroutines are running. Goroutines
// that are about to exit get a generous 3 seconds; one that is blocked
// for good never lets the count drop.
func settles(n int) bool {
	deadline := time.Now().Add(3 * time.Second)
	for runtime.NumGoroutine() > n {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
	return true
}

func TestTryReceive(t *testing.T) {
	empty := make(chan int)
	if v, ok := TryReceive(empty); v != 0 || ok {
		t.Errorf("TryReceive(empty channel) = %d, %v, want 0, false", v, ok)
	}
	ready := make(chan int, 1)
	ready <- 7
	if v, ok := TryReceive(ready); v != 7 || !ok {
		t.Errorf("TryReceive(channel holding 7) = %d, %v, want 7, true", v, ok)
	}
	closed := make(chan int)
	close(closed)
	if v, ok := TryReceive(closed); v != 0 || ok {
		t.Errorf("TryReceive(closed channel) = %d, %v, want 0, false", v, ok)
	}
}

func TestWithTimeoutFast(t *testing.T) {
	for _, want := range []int{0, 42, -1} {
		got, err := WithTimeout(func() int { return want }, 10*time.Second)
		if got != want || err != nil {
			t.Errorf("WithTimeout(func returning %d, 10s) = %d, %v, want %d, <nil>", want, got, err, want)
		}
	}
}

func TestWithTimeoutSlow(t *testing.T) {
	before := runtime.NumGoroutine()
	release := make(chan struct{})
	slow := func() int {
		<-release
		return 1
	}
	got, err := WithTimeout(slow, 50*time.Millisecond)
	close(release)
	if got != 0 || !errors.Is(err, ErrTimeout) {
		t.Fatalf("WithTimeout(func that blocks, 50ms) = %d, %v, want 0, ErrTimeout", got, err)
	}
	if !settles(before) {
		t.Errorf("WithTimeout(func that blocks, 50ms): after the func returned, its goroutine is still blocked; can it send its result when nobody receives?")
	}
}

func TestFirstOf(t *testing.T) {
	if got := FirstOf(); got != "" {
		t.Errorf("FirstOf() = %q, want \"\"", got)
	}

	never1, never2 := make(chan string), make(chan string)
	ready := make(chan string, 1)
	ready <- "b"
	if got := FirstOf(never1, ready, never2); got != "b" {
		t.Errorf("FirstOf(silent, channel holding \"b\", silent) = %q, want \"b\"", got)
	}

	only := make(chan string, 1)
	only <- "solo"
	if got := FirstOf(only); got != "solo" {
		t.Errorf("FirstOf(channel holding \"solo\") = %q, want \"solo\"", got)
	}

	late := make(chan string)
	go func() { late <- "late" }()
	if got := FirstOf(make(chan string), late); got != "late" {
		t.Errorf("FirstOf(silent, channel that gets \"late\" later) = %q, want \"late\"", got)
	}
}

func TestFirstOfStopsItsGoroutines(t *testing.T) {
	before := runtime.NumGoroutine()
	ready := make(chan string, 1)
	ready <- "x"
	silent := []<-chan string{make(chan string), make(chan string), make(chan string)}
	if got := FirstOf(silent[0], silent[1], ready, silent[2]); got != "x" {
		t.Fatalf("FirstOf(3 silent channels and one holding \"x\") = %q, want \"x\"", got)
	}
	if !settles(before) {
		t.Errorf("FirstOf(3 silent channels and one holding \"x\"): goroutines still waiting on the silent channels after it returned; close a done channel to stop them")
	}
}
