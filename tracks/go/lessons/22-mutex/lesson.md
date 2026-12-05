Channels move data between goroutines. Sometimes the data simply lives in one place, a cache or a set of counters, and many goroutines need to read and update it. Then you protect it with a **mutex** (mutual exclusion lock) from `sync`:

```go
type Stats struct {
	mu   sync.Mutex
	hits map[string]int
}

func (s *Stats) Hit(page string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hits[page]++
}
```

Between `Lock` and `Unlock` only one goroutine runs; the others wait in `Lock`. `defer s.mu.Unlock()` right after `Lock` is the idiom: the lock is released however the function returns, including by a panic or an early `return` you add next year. Keep the locked section short, and never call out to unknown code (callbacks, I/O) while holding a lock.

Maps deserve a special warning. Go's built-in map is **not** safe for concurrent use: a write at the same time as any other access is a data race, and the runtime often detects it and kills the program with `fatal error: concurrent map writes`. Unlike a panic, you cannot recover from that.

## Keep the lock in the type

Put the mutex in the struct, next to the fields it guards (by convention, directly above them), and do the locking in the methods. Callers then cannot forget it, and the type is safe by construction. Two things follow:

- Use **pointer receivers**. A mutex must never be copied: a copy is a separate lock, and a value receiver locks the copy. `go vet` reports copied locks.
- The zero value of `sync.Mutex` is an unlocked mutex, ready to use. A map field, though, still needs `make`, so give the type a constructor.

Do not return the guarded map itself from a method: the caller would read it without the lock, while other goroutines write it. Return a **copy** (`maps.Clone`) made while holding the lock.

## RWMutex

`sync.RWMutex` allows many readers *or* one writer. Readers use `RLock`/`RUnlock`, writers `Lock`/`Unlock`. It pays off when reads far outnumber writes; for short sections a plain `Mutex` is just as fast and simpler.

## sync/atomic

For a single number, `sync/atomic` is lighter than a mutex:

```go
var requests atomic.Int64
requests.Add(1)
n := requests.Load()
```

Atomics work on one value at a time. As soon as two values must change together (a count and a total), use a mutex.

## Mutex or channel?

Use a channel to hand data or ownership to another goroutine, or to signal an event. Use a mutex when goroutines share state that stays put. Both are idiomatic Go; pick the one that makes the code simpler.

## Assignment

In `counter.go`, complete `SafeCounter`; all methods must be safe for concurrent use:

- `NewSafeCounter() *SafeCounter` returns an empty counter.
- `Inc(key string)` adds one to the count of `key`.
- `Value(key string) int` returns the count of `key` (0 if never counted).
- `Snapshot() map[string]int` returns a copy of all counts (an empty, non-nil map for a new counter). Changing the copy must not change the counter, and later `Inc` calls must not change the copy.

The check runs 50 goroutines that each call `Inc` 100 times, mixed with `Value` and `Snapshot` calls, and expects every count to be exact.
