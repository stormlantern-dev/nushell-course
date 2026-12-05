package customerrors

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestFieldErrorMessage(t *testing.T) {
	cases := []struct {
		e    *FieldError
		want string
	}{
		{&FieldError{"email", "must contain @"}, "email: must contain @"},
		{&FieldError{"name", "is required"}, "name: is required"},
	}
	for _, tc := range cases {
		if got := tc.e.Error(); got != tc.want {
			t.Errorf("(&FieldError{%q, %q}).Error() = %q, want %q", tc.e.Field, tc.e.Problem, got, tc.want)
		}
	}
}

// fields lists the Field of every *FieldError joined into err, in order.
func fields(t *testing.T, u User, err error) []string {
	t.Helper()
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		t.Errorf("Validate(%+v) returned %T, want the result of errors.Join", u, err)
		return nil
	}
	var out []string
	for _, e := range joined.Unwrap() {
		var fe *FieldError
		if !errors.As(e, &fe) {
			t.Errorf("Validate(%+v): joined error %q (%T) is not a *FieldError", u, e, e)
			continue
		}
		out = append(out, fe.Field)
	}
	return out
}

func TestValidateOK(t *testing.T) {
	for _, u := range []User{
		{"Ada", "ada@example.com", 36},
		{"Ken", "k@x", 0},
		{"Old", "o@x", 150},
	} {
		if err := Validate(u); err != nil {
			t.Errorf("Validate(%+v) = %v (%T), want nil", u, err, err)
		}
	}
}

func TestValidateProblems(t *testing.T) {
	cases := []struct {
		u      User
		fields []string
		msg    string
	}{
		{User{}, []string{"name", "email"}, "name: is required\nemail: must contain @"},
		{User{"Ada", "ada", 200}, []string{"email", "age"}, "email: must contain @\nage: must be between 0 and 150"},
		{User{"   ", "a@b", -1}, []string{"name", "age"}, "name: is required\nage: must be between 0 and 150"},
		{User{"", "", -5}, []string{"name", "email", "age"}, "name: is required\nemail: must contain @\nage: must be between 0 and 150"},
		{User{"Bo", "bo.example.com", 30}, []string{"email"}, "email: must contain @"},
	}
	for _, tc := range cases {
		err := Validate(tc.u)
		if err == nil {
			t.Errorf("Validate(%+v) = nil, want problems with %v", tc.u, tc.fields)
			continue
		}
		if got := fields(t, tc.u, err); got != nil && !slices.Equal(got, tc.fields) {
			t.Errorf("Validate(%+v) reports fields %v, want %v", tc.u, got, tc.fields)
		}
		if err.Error() != tc.msg {
			t.Errorf("Validate(%+v).Error() = %q, want %q", tc.u, err.Error(), tc.msg)
		}
	}
}

func TestFirstBadField(t *testing.T) {
	cases := []struct {
		desc  string
		err   error
		field string
		ok    bool
	}{
		{"nil", nil, "", false},
		{"&FieldError{age}", &FieldError{"age", "too old"}, "age", true},
		{"fmt.Errorf(\"save: %w\", &FieldError{email})", fmt.Errorf("save: %w", &FieldError{"email", "bad"}), "email", true},
		{"errors.New(\"disk full\")", errors.New("disk full"), "", false},
		{"errors.Join(errors.New(\"x\"), &FieldError{name})", errors.Join(errors.New("x"), &FieldError{"name", "is required"}), "name", true},
		{"Validate(User{Name: \"Ada\", Age: 999})", Validate(User{Name: "Ada", Age: 999}), "email", true},
	}
	for _, tc := range cases {
		field, ok := FirstBadField(tc.err)
		if field != tc.field || ok != tc.ok {
			t.Errorf("FirstBadField(%s) = %q, %v, want %q, %v", tc.desc, field, ok, tc.field, tc.ok)
		}
	}
}
