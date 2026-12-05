package textio

import "io"

// CountingReader reads from R and counts the bytes read so far in N.
type CountingReader struct {
	R io.Reader
	N int
}

// Read reads from R into p, adds the number of bytes read to N, and
// returns what R returned.
func (c *CountingReader) Read(p []byte) (int, error) {
	return 0, io.EOF
}

// Count reads r to the end and returns the number of lines (a last line
// without a newline counts too), of words (runs of non-space characters)
// and of bytes. Lines up to 1 MiB long must work. An error from r is
// returned.
func Count(r io.Reader) (lines, words, bytes int, err error) {
	return 0, 0, 0, nil
}

// UpperWriter writes everything written to it to W in upper case.
type UpperWriter struct {
	W io.Writer
}

// Write writes p to W in upper case. It reports len(p) bytes written on
// success, and W's error otherwise.
func (u UpperWriter) Write(p []byte) (int, error) {
	return 0, nil
}
