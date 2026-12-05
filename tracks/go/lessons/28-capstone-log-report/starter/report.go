package main

import (
	"errors"
	"io"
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
	Path  string
	Count int
}

// Report summarises an access log. In JSON: "requests", "malformed",
// "by_status", "top_paths", "slowest_ms".
type Report struct {
	Requests  int         // well-formed lines
	Malformed int         // lines ParseLine rejected
	ByStatus  map[int]int // requests per status code
	TopPaths  []PathCount // most requested paths, most first; ties by path
	SlowestMs int64       // the longest duration, in whole milliseconds
}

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
	return Entry{}, nil
}

// Analyze reads an access log from r and reports on it, with the topN
// most requested paths. Blank lines are skipped; malformed lines are
// counted and otherwise ignored. ByStatus and TopPaths are never nil. An
// error reading r is returned.
func Analyze(r io.Reader, topN int) (Report, error) {
	return Report{}, nil
}
