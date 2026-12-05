package customerrors

import (
	"errors"
	"strings"
)

// User is what a sign-up form sends.
type User struct {
	Name  string
	Email string
	Age   int
}

// FieldError reports one problem with one field of a User.
type FieldError struct {
	Field   string // "name", "email" or "age"
	Problem string // e.g. "is required"
}

// Error returns the field and the problem: "email: must contain @".
func (e *FieldError) Error() string {
	return e.Field + ": " + e.Problem
}

// Validate checks u and returns nil if it is fine. Otherwise it returns all
// problems joined with errors.Join, each a *FieldError, in this order:
//   - name: "is required" if Name is empty or only spaces
//   - email: "must contain @" if Email has no "@"
//   - age: "must be between 0 and 150" if Age is outside 0..150
func Validate(u User) error {
	var problems []error
	if strings.TrimSpace(u.Name) == "" {
		problems = append(problems, &FieldError{"name", "is required"})
	}
	if !strings.Contains(u.Email, "@") {
		problems = append(problems, &FieldError{"email", "must contain @"})
	}
	if u.Age < 0 || u.Age > 150 {
		problems = append(problems, &FieldError{"age", "must be between 0 and 150"})
	}
	return errors.Join(problems...)
}

// FirstBadField returns the Field of the first *FieldError in err's tree
// (err itself, anything it wraps, anything joined into it) and true, or
// "" and false if there is none.
func FirstBadField(err error) (string, bool) {
	var fe *FieldError
	if errors.As(err, &fe) {
		return fe.Field, true
	}
	return "", false
}
