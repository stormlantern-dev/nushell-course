Go has no exceptions. A function that can fail returns an **error** as its last result, and the caller checks it right away:

```go
n, err := strconv.Atoi(s)
if err != nil {
	return 0, err // hand it up, or deal with it here
}
// n is good to use
```

`error` is an ordinary interface with one method, `Error() string`. A `nil` error means success. That is the whole mechanism: errors are **values** you return, compare, store and wrap like any other. The `if err != nil` lines are verbose, but they put every failure path in plain sight, and the compiler complains about a variable you assign and never use.

By convention, when the error is non-nil the other results are zero values and the caller ignores them.

## Making errors

`errors.New("empty key")` makes an error with a fixed message. `fmt.Errorf` formats one: `fmt.Errorf("port %d out of range", p)`. Messages start lower-case and have no final period, because they get chained: `open config: line 3: empty key`.

## Sentinel errors

When callers need to tell one failure from another, the package exports it as a variable, a **sentinel**:

```go
var ErrNotFound = errors.New("not found")
```

The standard library is full of these: `io.EOF`, `os.ErrNotExist`, `sql.ErrNoRows`. Callers compare against the variable, never against the message text.

## Wrapping

Passing an error up unchanged loses context: "empty key", but in which file, which line? Wrap it with `fmt.Errorf` and the **`%w`** verb:

```go
if err != nil {
	return fmt.Errorf("line %d: %w", n, err)
}
```

The new error's message is `line 3: empty key`, and it still **contains** the original. `errors.Is` looks through the whole chain:

```go
if errors.Is(err, ErrEmptyKey) { ... } // true, however deeply wrapped
```

This is why you use `errors.Is` and not `err == ErrEmptyKey`: `==` only matches the outer error, and fails as soon as anyone adds context.

The gotcha: `%v` formats the same message but does **not** wrap. The text looks identical, and `errors.Is` quietly returns false. Use `%w` when callers may want to inspect the cause; use `%v` when you deliberately hide it.

A handy helper for this lesson: `strings.Cut(s, "=")` returns the part before the first `=`, the part after, and whether it found one.

## Assignment

In `kv.go`:

- Create the sentinels with `errors.New`: `ErrNoSeparator` with message `no '=' separator` and `ErrEmptyKey` with message `empty key`.
- `ParseKV(s string) (key, value string, err error)` splits at the first `=` and trims spaces around key and value. No `=` gives `ErrNoSeparator`; an empty key gives `ErrEmptyKey`; on an error both strings are `""`. An empty value is fine, and the value may itself contain `=`.
- `ParseConfig(text string) (map[string]string, error)` parses one pair per line into a map, skipping blank lines (empty or only spaces). On the first bad line it returns `nil` and the error wrapped with its line number (from 1, blank lines count too), e.g. `line 3: empty key`, so that `errors.Is` still finds the sentinel. Empty text gives an empty map.
