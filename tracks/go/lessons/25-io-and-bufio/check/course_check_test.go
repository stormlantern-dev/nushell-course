package textio

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

// oneByte returns its input one byte per Read call.
type oneByte struct{ r io.Reader }

func (o oneByte) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return o.r.Read(p[:1])
}

// failing returns its data and then an error instead of io.EOF.
type failing struct {
	data string
	err  error
}

func (f *failing) Read(p []byte) (int, error) {
	if f.data == "" {
		return 0, f.err
	}
	n := copy(p, f.data)
	f.data = f.data[n:]
	return n, nil
}

var errDisk = errors.New("disk on fire")

func TestCountingReader(t *testing.T) {
	cr := &CountingReader{R: strings.NewReader("hello, world")}
	buf := make([]byte, 5)
	n, err := cr.Read(buf)
	if n != 5 || err != nil || string(buf) != "hello" || cr.N != 5 {
		t.Errorf("first Read(5-byte buffer) = %d, %v (read %q, N %d), want 5, <nil> (read \"hello\", N 5)", n, err, buf[:n], cr.N)
	}
	data, err := io.ReadAll(cr)
	if string(data) != ", world" || err != nil || cr.N != 12 {
		t.Errorf("io.ReadAll after that = %q, %v (N %d), want \", world\", <nil> (N 12)", data, err, cr.N)
	}

	fr := &CountingReader{R: &failing{"abc", errDisk}}
	data, err = io.ReadAll(fr)
	if string(data) != "abc" || !errors.Is(err, errDisk) || fr.N != 3 {
		t.Errorf("io.ReadAll(CountingReader over a reader that fails after \"abc\") = %q, %v (N %d), want \"abc\", %v (N 3)", data, err, fr.N, errDisk)
	}
}

func TestCount(t *testing.T) {
	cases := []struct {
		in                  string
		lines, words, bytes int
	}{
		{"", 0, 0, 0},
		{"\n", 1, 0, 1},
		{"one", 1, 1, 3},
		{"one two\n", 1, 2, 8},
		{"one two\nthree", 2, 3, 13},
		{"  lead and  trail  \n\n\tx\ty\n", 3, 5, 26},
		{"héllo wörld\n", 1, 2, 14},
		{"a\nb\nc\nd\n", 4, 4, 8},
	}
	for _, tc := range cases {
		for _, r := range []struct {
			name string
			r    io.Reader
		}{
			{"", strings.NewReader(tc.in)},
			{" (one byte per Read)", oneByte{strings.NewReader(tc.in)}},
		} {
			l, w, b, err := Count(r.r)
			if l != tc.lines || w != tc.words || b != tc.bytes || err != nil {
				t.Errorf("Count(%q)%s = %d, %d, %d, %v, want %d, %d, %d, <nil>", tc.in, r.name, l, w, b, err, tc.lines, tc.words, tc.bytes)
			}
		}
	}
}

func TestCountLongLine(t *testing.T) {
	long := strings.Repeat("word ", 100_000) // 500 000 bytes on one line
	in := "short\n" + long + "\nend"
	l, w, b, err := Count(strings.NewReader(in))
	if l != 3 || w != 100_002 || b != len(in) || err != nil {
		t.Errorf("Count(a 500 kB line between two short ones) = %d, %d, %d, %v, want 3, 100002, %d, <nil>", l, w, b, err, len(in))
	}
}

func TestCountError(t *testing.T) {
	_, _, _, err := Count(&failing{"one\ntwo\n", errDisk})
	if !errors.Is(err, errDisk) {
		t.Errorf("Count(reader that fails after two lines) error = %v, want %v", err, errDisk)
	}
}

func TestUpperWriter(t *testing.T) {
	cases := []string{"", "hello, world", "Go 1.27 ünïcode", "ıi"}
	for _, in := range cases {
		var sb strings.Builder
		n, err := io.Copy(UpperWriter{W: &sb}, strings.NewReader(in))
		if want := strings.ToUpper(in); sb.String() != want || n != int64(len(in)) || err != nil {
			t.Errorf("io.Copy(UpperWriter, %q) = %d, %v (wrote %q), want %d, <nil> (wrote %q)", in, n, err, sb.String(), len(in), want)
		}
	}

	var sb strings.Builder
	bw := bufio.NewWriter(UpperWriter{W: &sb})
	fmt.Fprintf(bw, "%s has %d lines\n", "report.txt", 12)
	if sb.Len() != 0 {
		t.Errorf("bufio.Writer over UpperWriter wrote %q before Flush, want nothing yet", sb.String())
	}
	if err := bw.Flush(); err != nil || sb.String() != "REPORT.TXT HAS 12 LINES\n" {
		t.Errorf("fmt.Fprintf through bufio.Writer, then Flush = %v (wrote %q), want <nil> (wrote %q)", err, sb.String(), "REPORT.TXT HAS 12 LINES\n")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write(p []byte) (int, error) { return 0, errDisk }

func TestUpperWriterError(t *testing.T) {
	n, err := UpperWriter{W: brokenWriter{}}.Write([]byte("abc"))
	if !errors.Is(err, errDisk) {
		t.Errorf("UpperWriter{W: failing writer}.Write(\"abc\") = %d, %v, want an error wrapping %v", n, err, errDisk)
	}
}
