package deferpanic

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestOpenAll(t *testing.T) {
	cases := []struct {
		names []string
		want  []string
	}{
		{[]string{"db", "cache", "log"}, []string{"open db", "open cache", "open log", "work", "close log", "close cache", "close db"}},
		{[]string{"file"}, []string{"open file", "work", "close file"}},
		{nil, []string{"work"}},
	}
	for _, tc := range cases {
		if got := OpenAll(tc.names); !slices.Equal(got, tc.want) {
			t.Errorf("OpenAll(%q) = %q, want %q", tc.names, got, tc.want)
		}
	}
}

// divide calls SafeDivide and turns a panic that escapes it into a test
// failure, so that one mistake does not stop the other tests.
func divide(t *testing.T, a, b int) (q int, ok bool, err error) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("SafeDivide(%d, %d) panicked: %v, want it to recover and return an error", a, b, r)
			ok = false
		}
	}()
	q, err = SafeDivide(a, b)
	return q, true, err
}

func TestSafeDivide(t *testing.T) {
	cases := []struct{ a, b, want int }{{7, 2, 3}, {-9, 3, -3}, {0, 5, 0}}
	for _, tc := range cases {
		if q, ok, err := divide(t, tc.a, tc.b); ok && (q != tc.want || err != nil) {
			t.Errorf("SafeDivide(%d, %d) = %d, %v, want %d, <nil>", tc.a, tc.b, q, err, tc.want)
		}
	}
	want := "safe divide: runtime error: integer divide by zero"
	for _, a := range []int{1, 0} {
		q, ok, err := divide(t, a, 0)
		if !ok {
			continue
		}
		if err == nil || err.Error() != want || q != 0 {
			t.Errorf("SafeDivide(%d, 0) = %d, %v, want 0, %q", a, q, err, want)
		}
	}
}

var errDisk = errors.New("disk on fire")

func TestSafely(t *testing.T) {
	cases := []struct {
		desc string
		f    func()
		msg  string // "" means no error
	}{
		{"func() {}", func() {}, ""},
		{"func() { panic(\"boom\") }", func() { panic("boom") }, "recovered: boom"},
		{"func() { panic(42) }", func() { panic(42) }, "recovered: 42"},
		{"func() { panic(errDisk) }", func() { panic(errDisk) }, "recovered: disk on fire"},
		{"func() { var m map[string]int; m[\"x\"] = 1 }", func() { var m map[string]int; m["x"] = 1 }, "recovered: assignment to entry in nil map"},
	}
	for _, tc := range cases {
		escaped, err := safely(tc.f)
		if escaped != nil {
			t.Errorf("Safely(%s) panicked: %v, want it to recover", tc.desc, escaped)
			continue
		}
		switch {
		case tc.msg == "" && err != nil:
			t.Errorf("Safely(%s) = %v, want <nil>", tc.desc, err)
		case tc.msg != "" && (err == nil || err.Error() != tc.msg):
			t.Errorf("Safely(%s) = %v, want %q", tc.desc, err, tc.msg)
		}
	}
	escaped, err := safely(func() { panic(fmt.Errorf("saving: %w", errDisk)) })
	if escaped == nil && !errors.Is(err, errDisk) {
		t.Errorf("errors.Is(Safely(func() { panic(fmt.Errorf(\"saving: %%w\", errDisk)) }), errDisk) = false, want true (wrap an error panic value with %%w)")
	}
}

func safely(f func()) (escaped any, err error) {
	defer func() { escaped = recover() }()
	return nil, Safely(f)
}
