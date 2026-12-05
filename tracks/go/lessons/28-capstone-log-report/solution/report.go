package main

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrMalformed is wrapped by every error ParseLine returns.
var ErrMalformed = errors.New("malformed log line")

// Entry is one request from the access log.
type Entry struct {
	Time     time.Time
	Method   string
	Path     string
	Status   int
	Duration time.Duration
}

// PathCount is a path and how many requests it got. In JSON: "path",
// "count".
type PathCount struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

// Report summarises an access log. In JSON: "requests", "malformed",
// "by_status", "top_paths", "slowest_ms".
type Report struct {
	Requests  int         `json:"requests"`   // well-formed lines
	Malformed int         `json:"malformed"`  // lines ParseLine rejected
	ByStatus  map[int]int `json:"by_status"`  // requests per status code
	TopPaths  []PathCount `json:"top_paths"`  // most requested paths, most first; ties by path
	SlowestMs int64       `json:"slowest_ms"` // the longest duration, in whole milliseconds
}

var methods = []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}

// ParseLine parses a line like
//
//	2026-12-05T10:00:00Z GET /api/users 200 12ms
//
// five fields separated by spaces: an RFC 3339 time, a method (GET,
// HEAD, POST, PUT, PATCH, DELETE or OPTIONS), a path starting with "/",
// a status from 100 to 599, and a duration of 0 or more (as
// time.ParseDuration reads it). Anything else is an error wrapping
// ErrMalformed.
func ParseLine(line string) (Entry, error) {
	f := strings.Fields(line)
	if len(f) != 5 {
		return Entry{}, fmt.Errorf("%w: %d fields, want 5", ErrMalformed, len(f))
	}
	t, err := time.Parse(time.RFC3339, f[0])
	if err != nil {
		return Entry{}, fmt.Errorf("%w: time %q", ErrMalformed, f[0])
	}
	if !slices.Contains(methods, f[1]) {
		return Entry{}, fmt.Errorf("%w: method %q", ErrMalformed, f[1])
	}
	if !strings.HasPrefix(f[2], "/") {
		return Entry{}, fmt.Errorf("%w: path %q", ErrMalformed, f[2])
	}
	status, err := strconv.Atoi(f[3])
	if err != nil || status < 100 || status > 599 {
		return Entry{}, fmt.Errorf("%w: status %q", ErrMalformed, f[3])
	}
	d, err := time.ParseDuration(f[4])
	if err != nil || d < 0 {
		return Entry{}, fmt.Errorf("%w: duration %q", ErrMalformed, f[4])
	}
	return Entry{Time: t, Method: f[1], Path: f[2], Status: status, Duration: d}, nil
}

// Analyze reads an access log from r and reports on it, with the topN
// most requested paths. Blank lines are skipped; malformed lines are
// counted and otherwise ignored. ByStatus and TopPaths are never nil. An
// error reading r is returned.
func Analyze(r io.Reader, topN int) (Report, error) {
	rep := Report{ByStatus: map[int]int{}, TopPaths: []PathCount{}}
	paths := map[string]int{}
	var slowest time.Duration
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		e, err := ParseLine(line)
		if err != nil {
			rep.Malformed++
			continue
		}
		rep.Requests++
		rep.ByStatus[e.Status]++
		paths[e.Path]++
		slowest = max(slowest, e.Duration)
	}
	if err := sc.Err(); err != nil {
		return Report{}, err
	}
	rep.SlowestMs = slowest.Milliseconds()

	for p, n := range paths {
		rep.TopPaths = append(rep.TopPaths, PathCount{p, n})
	}
	slices.SortFunc(rep.TopPaths, func(a, b PathCount) int {
		if a.Count != b.Count {
			return cmp.Compare(b.Count, a.Count)
		}
		return cmp.Compare(a.Path, b.Path)
	})
	rep.TopPaths = rep.TopPaths[:min(max(topN, 0), len(rep.TopPaths))]
	return rep, nil
}
