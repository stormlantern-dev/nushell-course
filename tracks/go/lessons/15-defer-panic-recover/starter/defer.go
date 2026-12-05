package deferpanic

// OpenAll simulates opening a resource per name, doing some work, and
// closing them again. It returns what happened, in order: "open <name>" for
// each name, then "work", then "close <name>" for each name in reverse
// order. Use defer for the closing.
func OpenAll(names []string) (log []string) {
	return nil
}

// SafeDivide returns a / b. Dividing by zero panics in Go; SafeDivide
// recovers from that panic and returns 0 and an error instead, with the
// message "safe divide: " followed by the panic value, e.g.
// "safe divide: runtime error: integer divide by zero".
func SafeDivide(a, b int) (q int, err error) {
	return 0, nil
}

// Safely calls f. If f panics, Safely recovers and returns an error with
// the message "recovered: " followed by the panic value. If the panic
// value is itself an error, the returned error wraps it (errors.Is finds
// it). If f returns normally, Safely returns nil.
func Safely(f func()) (err error) {
	f()
	return nil
}
