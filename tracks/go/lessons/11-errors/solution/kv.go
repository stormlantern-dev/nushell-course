package errorvalues

import (
	"errors"
	"fmt"
	"strings"
)

// ErrNoSeparator means a line has no "=". Its message is "no '=' separator".
var ErrNoSeparator = errors.New("no '=' separator")

// ErrEmptyKey means the part before "=" is empty. Its message is "empty key".
var ErrEmptyKey = errors.New("empty key")

// ParseKV splits "key=value" at the first "=" and trims spaces around both
// parts. Without "=" it returns ErrNoSeparator; with an empty key (after
// trimming) it returns ErrEmptyKey. On an error, key and value are "".
// An empty value is fine: "name=" gives ("name", "", nil).
func ParseKV(s string) (key, value string, err error) {
	k, v, found := strings.Cut(s, "=")
	if !found {
		return "", "", ErrNoSeparator
	}
	k = strings.TrimSpace(k)
	if k == "" {
		return "", "", ErrEmptyKey
	}
	return k, strings.TrimSpace(v), nil
}

// ParseConfig parses text with one key=value pair per line into a map.
// Blank lines (or lines of only spaces) are skipped. On the first bad line
// it returns a nil map and ParseKV's error wrapped with the line number,
// counting from 1: "line 3: empty key".
func ParseConfig(text string) (map[string]string, error) {
	config := make(map[string]string)
	for i, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		k, v, err := ParseKV(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		config[k] = v
	}
	return config, nil
}
