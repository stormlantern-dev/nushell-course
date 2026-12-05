package errorvalues

import (
	"errors"
	"maps"
	"testing"
)

func TestSentinels(t *testing.T) {
	if ErrNoSeparator == nil || ErrNoSeparator.Error() != "no '=' separator" {
		t.Errorf("ErrNoSeparator = %v, want an error with message \"no '=' separator\"", ErrNoSeparator)
	}
	if ErrEmptyKey == nil || ErrEmptyKey.Error() != "empty key" {
		t.Errorf("ErrEmptyKey = %v, want an error with message \"empty key\"", ErrEmptyKey)
	}
}

func TestParseKV(t *testing.T) {
	cases := []struct {
		in, key, value string
	}{
		{"name=Ada", "name", "Ada"},
		{" port = 8080 ", "port", "8080"},
		{"empty=", "empty", ""},
		{"url=a=b", "url", "a=b"},
	}
	for _, tc := range cases {
		k, v, err := ParseKV(tc.in)
		if k != tc.key || v != tc.value || err != nil {
			t.Errorf("ParseKV(%q) = %q, %q, %v, want %q, %q, <nil>", tc.in, k, v, err, tc.key, tc.value)
		}
	}
}

func TestParseKVErrors(t *testing.T) {
	cases := []struct {
		in   string
		want error
		name string
	}{
		{"novalue", ErrNoSeparator, "ErrNoSeparator"},
		{"", ErrNoSeparator, "ErrNoSeparator"},
		{"=x", ErrEmptyKey, "ErrEmptyKey"},
		{"   = x", ErrEmptyKey, "ErrEmptyKey"},
	}
	for _, tc := range cases {
		k, v, err := ParseKV(tc.in)
		if err == nil || !errors.Is(err, tc.want) {
			t.Errorf("ParseKV(%q) error = %v, want %s", tc.in, err, tc.name)
			continue
		}
		if k != "" || v != "" {
			t.Errorf("ParseKV(%q) = %q, %q with an error, want \"\", \"\"", tc.in, k, v)
		}
	}
}

func TestParseConfig(t *testing.T) {
	text := "name = Ada\n\nlang=Go\n   \nempty=\n"
	want := map[string]string{"name": "Ada", "lang": "Go", "empty": ""}
	got, err := ParseConfig(text)
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("ParseConfig(%q) = %v, %v, want %v, <nil>", text, got, err, want)
	}
	if got, err := ParseConfig(""); err != nil || got == nil || len(got) != 0 {
		t.Errorf("ParseConfig(\"\") = %#v, %v, want an empty (non-nil) map, <nil>", got, err)
	}
}

func TestParseConfigErrors(t *testing.T) {
	cases := []struct {
		text string
		is   error
		name string
		msg  string
	}{
		{"a=1\nb\n", ErrNoSeparator, "ErrNoSeparator", "line 2: no '=' separator"},
		{"a=1\n\n=3", ErrEmptyKey, "ErrEmptyKey", "line 3: empty key"},
		{"oops", ErrNoSeparator, "ErrNoSeparator", "line 1: no '=' separator"},
	}
	for _, tc := range cases {
		got, err := ParseConfig(tc.text)
		if err == nil {
			t.Errorf("ParseConfig(%q) error = <nil>, want %q", tc.text, tc.msg)
			continue
		}
		if err.Error() != tc.msg {
			t.Errorf("ParseConfig(%q) error = %q, want %q", tc.text, err.Error(), tc.msg)
		}
		if !errors.Is(err, tc.is) {
			t.Errorf("errors.Is(ParseConfig(%q) error, %s) = false, want true (wrap with %%w)", tc.text, tc.name)
		}
		if got != nil {
			t.Errorf("ParseConfig(%q) map = %v with an error, want nil", tc.text, got)
		}
	}
}
