package deferpanic

import "fmt"

// OpenAll simulates opening a resource per name, doing some work, and
// closing them again. It returns what happened, in order: "open <name>" for
// each name, then "work", then "close <name>" for each name in reverse
// order. Use defer for the closing.
func OpenAll(names []string) (log []string) {
	for _, name := range names {
		log = append(log, "open "+name)
		defer func() {
			log = append(log, "close "+name)
		}()
	}
	log = append(log, "work")
	return log
}

// SafeDivide returns a / b. Dividing by zero panics in Go; SafeDivide
// recovers from that panic and returns 0 and an error instead, with the
// message "safe divide: " followed by the panic value, e.g.
// "safe divide: runtime error: integer divide by zero".
func SafeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			q = 0
			err = fmt.Errorf("safe divide: %v", r)
		}
	}()
	return a / b, nil
}

// Safely calls f. If f panics, Safely recovers and returns an error with
// the message "recovered: " followed by the panic value. If the panic
// value is itself an error, the returned error wraps it (errors.Is finds
// it). If f returns normally, Safely returns nil.
func Safely(f func()) (err error) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if e, ok := r.(error); ok {
			err = fmt.Errorf("recovered: %w", e)
		} else {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	f()
	return nil
}
