package textio

import (
	"bufio"
	"bytes"
	"io"
	"strings"
)

// CountingReader reads from R and counts the bytes read so far in N.
type CountingReader struct {
	R io.Reader
	N int
}

// Read reads from R into p, adds the number of bytes read to N, and
// returns what R returned.
func (c *CountingReader) Read(p []byte) (int, error) {
	n, err := c.R.Read(p)
	c.N += n
	return n, err
}

// Count reads r to the end and returns the number of lines (a last line
// without a newline counts too), of words (runs of non-space characters)
// and of bytes. Lines up to 1 MiB long must work. An error from r is
// returned.
func Count(r io.Reader) (lines, words, bytes int, err error) {
	cr := &CountingReader{R: r}
	sc := bufio.NewScanner(cr)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		lines++
		words += len(strings.Fields(sc.Text()))
	}
	return lines, words, cr.N, sc.Err()
}

// UpperWriter writes everything written to it to W in upper case.
type UpperWriter struct {
	W io.Writer
}

// Write writes p to W in upper case. It reports len(p) bytes written on
// success, and W's error otherwise.
func (u UpperWriter) Write(p []byte) (int, error) {
	if _, err := u.W.Write(bytes.ToUpper(p)); err != nil {
		return 0, err
	}
	return len(p), nil
}
