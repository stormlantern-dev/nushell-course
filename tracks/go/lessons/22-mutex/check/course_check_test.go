package mutex

import (
	"fmt"
	"maps"
	"runtime"
	"sync"
	"testing"
)

func TestEmpty(t *testing.T) {
	c := NewSafeCounter()
	if got := c.Value("x"); got != 0 {
		t.Errorf("NewSafeCounter().Value(\"x\") = %d, want 0", got)
	}
	if got := c.Snapshot(); got == nil || len(got) != 0 {
		t.Errorf("NewSafeCounter().Snapshot() = %v, want an empty, non-nil map", got)
	}
}

func TestInc(t *testing.T) {
	c := NewSafeCounter()
	for _, k := range []string{"a", "b", "a", "c", "a", "b"} {
		c.Inc(k)
	}
	for k, want := range map[string]int{"a": 3, "b": 2, "c": 1, "d": 0} {
		if got := c.Value(k); got != want {
			t.Errorf("after Inc a, b, a, c, a, b: Value(%q) = %d, want %d", k, got, want)
		}
	}
}

func TestConcurrentInc(t *testing.T) {
	const workers, perWorker = 50, 100
	keys := []string{"red", "green", "blue"}
	c := NewSafeCounter()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := range perWorker {
				c.Inc(keys[(w+i)%len(keys)])
				if i%10 == 0 {
					c.Value("red")
					c.Snapshot()
					runtime.Gosched()
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	want := map[string]int{}
	for w := range workers {
		for i := range perWorker {
			want[keys[(w+i)%len(keys)]]++
		}
	}
	for _, k := range keys {
		if got := c.Value(k); got != want[k] {
			t.Errorf("%d goroutines × %d Inc: Value(%q) = %d, want %d", workers, perWorker, k, got, want[k])
		}
	}
	if got := c.Snapshot(); !maps.Equal(got, want) {
		t.Errorf("%d goroutines × %d Inc: Snapshot() = %v, want %v", workers, perWorker, got, want)
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	c := NewSafeCounter()
	c.Inc("a")
	snap := c.Snapshot()
	if snap == nil {
		t.Fatalf("Snapshot() = nil, want map[a:1]")
	}
	snap["a"] = 100
	snap["b"] = 5
	if got := c.Value("a"); got != 1 {
		t.Errorf("after changing the snapshot: Value(\"a\") = %d, want 1", got)
	}
	if got := c.Value("b"); got != 0 {
		t.Errorf("after changing the snapshot: Value(\"b\") = %d, want 0", got)
	}
	c.Inc("a")
	if got := snap["a"]; got != 100 {
		t.Errorf("Inc after Snapshot changed the snapshot: snap[\"a\"] = %d, want 100", got)
	}
	if got := fmt.Sprint(c.Snapshot()); got != "map[a:2]" {
		t.Errorf("Snapshot() = %s, want map[a:2]", got)
	}
}
