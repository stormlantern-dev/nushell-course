Time to put the pieces together: a small command-line tool that reads a web server's access log and reports on it. Each line looks like this:

```
2026-12-05T10:00:00Z GET /api/users 200 12ms
```

time (RFC 3339), method, path, status, duration. Real logs are messy, so the tool must survive lines that do not fit, count them, and carry on.

## How to structure it

Split parsing from aggregating. `ParseLine` turns one string into an `Entry` or an error, and knows nothing about files; `Analyze` reads lines from an `io.Reader` and builds the `Report`; `main` connects standard input to `Analyze` and prints JSON. Each part is testable on its own, and `Analyze` works the same on a file, a network stream or a `strings.NewReader` in a test.

Useful pieces from earlier lessons:

- `strings.Fields(line)` splits on runs of whitespace, so double spaces are harmless.
- `time.Parse(time.RFC3339, s)`, `strconv.Atoi(s)` and `time.ParseDuration(s)` (`"12ms"`, `"1.5s"`) do the field parsing; each returns an error you can turn into yours.
- A **sentinel error** with `%w` lets callers ask what kind of failure it was, while the message still says what was wrong:

```go
var ErrMalformed = errors.New("malformed log line")

return Entry{}, fmt.Errorf("%w: status %q", ErrMalformed, f[3])
// errors.Is(err, ErrMalformed) == true
```

- `bufio.Scanner` reads lines; check `sc.Err()` after the loop.
- A `time.Duration` is an integer count of nanoseconds, so `<`, `>` and `max` work on it, and `d.Milliseconds()` gives the whole milliseconds as an `int64` (`1.5ms` gives 1).

## Top N with a tie-break

Counting is a `map[string]int`. Maps have no order, so for a ranking you copy the counts into a slice and sort it. Without a tie-break, paths with equal counts come out in random order and your output changes from run to run. `slices.SortFunc` takes a comparison that returns negative, zero or positive; `cmp.Compare` produces exactly that:

```go
slices.SortFunc(counts, func(a, b PathCount) int {
	if a.Count != b.Count {
		return cmp.Compare(b.Count, a.Count) // b first: descending
	}
	return cmp.Compare(a.Path, b.Path) // then by path, ascending
})
```

Then keep the first `n`, careful when there are fewer than `n` (the built-in `min` helps).

## The output

`encoding/json` encodes the report through its struct tags. A `map[int]int` becomes an object with string keys (`{"200":7}`), sorted. And remember the nil trap: a nil slice encodes as `null`, a nil map as `null`; initialise both, so that an empty log gives `[]` and `{}`.

`main.go` is ready: it reads standard input, calls `Analyze` with a top 3, and prints the report indented. In this course's shell, Nushell, you feed it a file with a pipe (Nushell has no `<` redirection):

```
open --raw access.log | go run .
```

## Assignment

In `report.go`:

- Add JSON tags: `PathCount` as `path`, `count`; `Report` as `requests`, `malformed`, `by_status`, `top_paths`, `slowest_ms`.
- `ParseLine(line string) (Entry, error)`: exactly five whitespace-separated fields; an RFC 3339 time; a method that is one of GET, HEAD, POST, PUT, PATCH, DELETE, OPTIONS; a path that starts with `/`; a status from 100 to 599; a duration of 0 or more. Every error wraps `ErrMalformed`.
- `Analyze(r io.Reader, topN int) (Report, error)`: skip blank (empty or all-space) lines; count malformed lines in `Malformed` and well-formed ones in `Requests`; count requests per status in `ByStatus`; put the `topN` most requested paths in `TopPaths`, most first, equal counts by path (none for a `topN` of 0 or less); set `SlowestMs` to the longest duration in whole milliseconds. `ByStatus` and `TopPaths` are never nil. A read error from `r` is returned.

Try it on `access.log`: 12 requests, 2 malformed lines, and a three-way tie for third place.
