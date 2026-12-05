Most I/O in Go goes through two tiny interfaces from package `io`:

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}
```

Files (`*os.File`), network connections, HTTP bodies, `strings.NewReader("...")`, `bytes.Buffer`, gzip streams: all are Readers or Writers or both. Code written against the interfaces works with every one of them, and in tests you feed it a `strings.NewReader` instead of a file.

## The Read contract

`Read` fills *up to* `len(p)` bytes and returns how many, `n`. It may return fewer than you asked for, even when more data follows. At the end it returns `io.EOF`, which is not a failure but the normal end of the stream. Process the `n` bytes **before** looking at `err`: a reader may return data and `io.EOF` in the same call. Because the contract is fiddly, you rarely call `Read` yourself; helpers do it: `io.ReadAll(r)`, `io.Copy(w, r)` (streams from r to w without loading everything into memory), and `bufio`.

Since Reader is an interface, you write your own by giving a type a `Read` method. Wrappers are common: a reader that holds another reader, passes `Read` through and does something on the way, such as counting, limiting or decompressing.

## bufio

`bufio.Scanner` reads a stream piece by piece: lines by default, or words with `sc.Split(bufio.ScanWords)`.

```go
sc := bufio.NewScanner(r)
for sc.Scan() {
	line := sc.Text() // without the "\n" (and without "\r\n")
}
if err := sc.Err(); err != nil { // nil at a normal EOF
	return err
}
```

Two gotchas. `Scan` returns `false` both at the end and on an error, so always check `sc.Err()` after the loop. And a line longer than 64 KiB stops the scanner with `bufio.ErrTooLong`; `sc.Buffer(make([]byte, 64*1024), maxLen)` raises the limit.

`bufio.Writer` collects small writes in a buffer and passes them on in large chunks: much faster when you write line by line to a file or a socket. It holds data until it is full, so call `Flush` at the end, or the tail is lost.

```go
w := bufio.NewWriter(os.Stdout)
defer w.Flush()
fmt.Fprintf(w, "%d lines\n", n) // Fprintf writes to any io.Writer
```

## The Write contract

`Write` must return `len(p)` when it succeeds; returning less means "short write" and needs a non-nil error. `n` counts the bytes of **`p`** that were consumed, not what your writer passed on. A writer that transforms data (compresses, upper-cases) may write a different number of bytes downstream and still returns `len(p)`.

## Assignment

In `textio.go`:

- `CountingReader` wraps `R`; its `Read` passes through to `R`, adds the bytes read to `N`, and returns what `R` returned.
- `Count(r io.Reader) (lines, words, bytes int, err error)` reads `r` to the end, like `wc`. Lines are what `bufio.Scanner` sees (a last line without a newline counts too), words are runs of non-space characters (`strings.Fields`), bytes are all bytes read: use a `CountingReader`. Lines up to 1 MiB must work, and an error from `r` is returned.
- `UpperWriter.Write(p)` writes `p` in upper case (`bytes.ToUpper`) to `W` and returns `len(p)`, or `W`'s error. Careful: upper case is not always the same length in bytes (`ı` → `I`).
