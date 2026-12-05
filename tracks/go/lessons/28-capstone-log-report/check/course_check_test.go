package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"
)

func TestParseLine(t *testing.T) {
	cases := []struct {
		line string
		want Entry
	}{
		{"2026-12-05T10:00:00Z GET /api/users 200 12ms",
			Entry{time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC), "GET", "/api/users", 200, 12 * time.Millisecond}},
		{"2026-12-05T11:30:00+01:00   POST /login  302 1.5s",
			Entry{time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC), "POST", "/login", 302, 1500 * time.Millisecond}},
		{"2026-12-05T10:00:00Z DELETE / 599 0s",
			Entry{time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC), "DELETE", "/", 599, 0}},
	}
	for _, tc := range cases {
		got, err := ParseLine(tc.line)
		if err != nil || !got.Time.Equal(tc.want.Time) || got.Method != tc.want.Method || got.Path != tc.want.Path ||
			got.Status != tc.want.Status || got.Duration != tc.want.Duration {
			t.Errorf("ParseLine(%q) = %+v, %v, want %+v, <nil>", tc.line, got, err, tc.want)
		}
	}
}

func TestParseLineMalformed(t *testing.T) {
	bad := []string{
		"",
		"this line is not a log entry",
		"2026-12-05T10:00:00Z GET /api/users 200",
		"2026-12-05T10:00:00Z GET /api/users 200 12ms extra",
		"yesterday GET /api/users 200 12ms",
		"2026-12-05 GET /api/users 200 12ms",
		"2026-12-05T10:00:00Z get /api/users 200 12ms",
		"2026-12-05T10:00:00Z FETCH /api/users 200 12ms",
		"2026-12-05T10:00:00Z GET api/users 200 12ms",
		"2026-12-05T10:00:00Z GET /api/users OK 12ms",
		"2026-12-05T10:00:00Z GET /api/users 99 12ms",
		"2026-12-05T10:00:00Z GET /api/users 600 12ms",
		"2026-12-05T10:00:00Z GET /api/users 200 12",
		"2026-12-05T10:00:00Z GET /api/users 200 eleven",
		"2026-12-05T10:00:00Z GET /api/users 200 -5ms",
	}
	for _, line := range bad {
		if got, err := ParseLine(line); !errors.Is(err, ErrMalformed) {
			t.Errorf("ParseLine(%q) = %+v, %v, want an error wrapping ErrMalformed", line, got, err)
		}
	}
}

const sample = `2026-12-05T10:00:00Z GET /b 200 12ms
2026-12-05T10:00:01Z GET /a 404 8ms
not a log line

2026-12-05T10:00:02Z POST /c 201 250ms
2026-12-05T10:00:03Z GET /b 200 3ms
   
2026-12-05T10:00:04Z GET /a 200 1.5ms
2026-12-05T10:00:05Z GET /b 500 7ms
2026-12-05T10:00:06Z GET /d 200 x
2026-12-05T10:00:07Z GET /a 200 249.9ms
`

func TestAnalyze(t *testing.T) {
	cases := []struct {
		topN int
		want []PathCount
	}{
		{0, []PathCount{}},
		{-1, []PathCount{}},
		{1, []PathCount{{"/a", 3}}},
		{2, []PathCount{{"/a", 3}, {"/b", 3}}},
		{10, []PathCount{{"/a", 3}, {"/b", 3}, {"/c", 1}}},
	}
	for _, tc := range cases {
		got, err := Analyze(strings.NewReader(sample), tc.topN)
		if err != nil {
			t.Errorf("Analyze(sample, %d) error: %v", tc.topN, err)
			continue
		}
		if got.Requests != 7 || got.Malformed != 2 {
			t.Errorf("Analyze(sample, %d): Requests, Malformed = %d, %d, want 7, 2 (blank lines are not malformed)", tc.topN, got.Requests, got.Malformed)
		}
		if want := map[int]int{200: 4, 201: 1, 404: 1, 500: 1}; !maps.Equal(got.ByStatus, want) {
			t.Errorf("Analyze(sample, %d): ByStatus = %v, want %v", tc.topN, got.ByStatus, want)
		}
		if fmt.Sprint(got.TopPaths) != fmt.Sprint(tc.want) || got.TopPaths == nil {
			t.Errorf("Analyze(sample, %d): TopPaths = %v, want %v (most first, ties by path)", tc.topN, got.TopPaths, tc.want)
		}
		if got.SlowestMs != 250 {
			t.Errorf("Analyze(sample, %d): SlowestMs = %d, want 250", tc.topN, got.SlowestMs)
		}
	}
}

func TestAnalyzeEmpty(t *testing.T) {
	got, err := Analyze(strings.NewReader(""), 3)
	if err != nil || got.Requests != 0 || got.Malformed != 0 || got.ByStatus == nil || len(got.ByStatus) != 0 ||
		got.TopPaths == nil || len(got.TopPaths) != 0 || got.SlowestMs != 0 {
		t.Errorf("Analyze(empty, 3) = %+v, %v, want an empty report with non-nil ByStatus and TopPaths, <nil>", got, err)
	}
}

func TestReportJSON(t *testing.T) {
	log := "2026-12-05T10:00:00Z GET /x 200 12ms\nbroken\n2026-12-05T10:00:01Z GET /y 404 3ms\n2026-12-05T10:00:02Z GET /x 200 1s\n"
	rep, err := Analyze(strings.NewReader(log), 5)
	if err != nil {
		t.Fatalf("Analyze error: %v", err)
	}
	got, err := json.Marshal(rep)
	want := `{"requests":3,"malformed":1,"by_status":{"200":2,"404":1},"top_paths":[{"path":"/x","count":2},{"path":"/y","count":1}],"slowest_ms":1000}`
	if string(got) != want || err != nil {
		t.Errorf("json.Marshal(report) = %s, %v, want %s, <nil>", got, err, want)
	}

	empty, _ := Analyze(strings.NewReader(""), 3)
	got, err = json.Marshal(empty)
	want = `{"requests":0,"malformed":0,"by_status":{},"top_paths":[],"slowest_ms":0}`
	if string(got) != want || err != nil {
		t.Errorf("json.Marshal(report of an empty log) = %s, %v, want %s, <nil>", got, err, want)
	}
}

type failing struct{ data string }

func (f *failing) Read(p []byte) (int, error) {
	if f.data == "" {
		return 0, errors.New("connection reset")
	}
	n := copy(p, f.data)
	f.data = f.data[n:]
	return n, nil
}

func TestAnalyzeReadError(t *testing.T) {
	_, err := Analyze(&failing{"2026-12-05T10:00:00Z GET /x 200 12ms\n"}, 3)
	if err == nil || !strings.Contains(err.Error(), "connection reset") {
		t.Errorf("Analyze(reader that fails after one line, 3) error = %v, want the reader's error \"connection reset\"", err)
	}
}
