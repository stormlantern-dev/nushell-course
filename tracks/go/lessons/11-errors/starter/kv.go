package errorvalues

// ErrNoSeparator means a line has no "=". Its message is "no '=' separator".
// TODO: create it with errors.New.
var ErrNoSeparator error

// ErrEmptyKey means the part before "=" is empty. Its message is "empty key".
// TODO: create it with errors.New.
var ErrEmptyKey error

// ParseKV splits "key=value" at the first "=" and trims spaces around both
// parts. Without "=" it returns ErrNoSeparator; with an empty key (after
// trimming) it returns ErrEmptyKey. On an error, key and value are "".
// An empty value is fine: "name=" gives ("name", "", nil).
func ParseKV(s string) (key, value string, err error) {
	return "", "", nil
}

// ParseConfig parses text with one key=value pair per line into a map.
// Blank lines (or lines of only spaces) are skipped. On the first bad line
// it returns a nil map and ParseKV's error wrapped with the line number,
// counting from 1: "line 3: empty key".
func ParseConfig(text string) (map[string]string, error) {
	return nil, nil
}
