package notes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// do sends one request to h and returns the status and the trimmed body.
func do(t *testing.T, h http.Handler, method, path, body string) (int, string) {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if method != http.MethodDelete {
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("%s %s: Content-Type = %q, want application/json", method, path, ct)
		}
	}
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func call(method, path, body string) string {
	if body == "" {
		return method + " " + path
	}
	return method + " " + path + " " + body
}

func TestEmptyList(t *testing.T) {
	code, body := do(t, NewServer(), "GET", "/notes", "")
	if code != 200 || body != "[]" {
		t.Errorf("GET /notes on a new server = %d %s, want 200 []", code, body)
	}
}

func TestCreateAndGet(t *testing.T) {
	h := NewServer()
	steps := []struct {
		method, path, body string
		wantCode           int
		wantBody           string
	}{
		{"POST", "/notes", `{"text":"buy milk"}`, 201, `{"id":1,"text":"buy milk"}`},
		{"POST", "/notes", `{"text":"call Ada"}`, 201, `{"id":2,"text":"call Ada"}`},
		{"GET", "/notes", "", 200, `[{"id":1,"text":"buy milk"},{"id":2,"text":"call Ada"}]`},
		{"GET", "/notes/1", "", 200, `{"id":1,"text":"buy milk"}`},
		{"GET", "/notes/2", "", 200, `{"id":2,"text":"call Ada"}`},
	}
	for _, s := range steps {
		code, body := do(t, h, s.method, s.path, s.body)
		if code != s.wantCode || body != s.wantBody {
			t.Errorf("%s = %d %s, want %d %s", call(s.method, s.path, s.body), code, body, s.wantCode, s.wantBody)
		}
	}
}

// errorBody reports whether body is {"error":"<something>"}.
func errorBody(body string) bool {
	var e struct {
		Error string `json:"error"`
	}
	return json.Unmarshal([]byte(body), &e) == nil && e.Error != ""
}

func TestErrors(t *testing.T) {
	h := NewServer()
	do(t, h, "POST", "/notes", `{"text":"buy milk"}`)
	cases := []struct {
		method, path, body string
		wantCode           int
	}{
		{"GET", "/notes/2", "", 404},
		{"GET", "/notes/0", "", 404},
		{"GET", "/notes/abc", "", 404},
		{"POST", "/notes", `{"text":`, 400},
		{"POST", "/notes", `not json`, 400},
		{"POST", "/notes", `{"text":""}`, 400},
		{"POST", "/notes", `{"title":"wrong field"}`, 400},
	}
	for _, tc := range cases {
		code, body := do(t, h, tc.method, tc.path, tc.body)
		if code != tc.wantCode || !errorBody(body) {
			t.Errorf("%s = %d %s, want %d {\"error\":\"...\"}", call(tc.method, tc.path, tc.body), code, body, tc.wantCode)
		}
	}
	if code, body := do(t, h, "GET", "/notes", ""); code != 200 || body != `[{"id":1,"text":"buy milk"}]` {
		t.Errorf("GET /notes after the failed requests = %d %s, want 200 [{\"id\":1,\"text\":\"buy milk\"}]", code, body)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	code, _ := do(t, NewServer(), "DELETE", "/notes", "")
	if code != 405 {
		t.Errorf("DELETE /notes = %d, want 405", code)
	}
}

func TestServersAreIndependent(t *testing.T) {
	a, b := NewServer(), NewServer()
	do(t, a, "POST", "/notes", `{"text":"only in a"}`)
	if code, body := do(t, b, "GET", "/notes", ""); code != 200 || body != "[]" {
		t.Errorf("GET /notes on a second server after POST on the first = %d %s, want 200 []", code, body)
	}
	if code, body := do(t, b, "POST", "/notes", `{"text":"first in b"}`); code != 201 || body != `{"id":1,"text":"first in b"}` {
		t.Errorf("POST /notes {\"text\":\"first in b\"} on a second server = %d %s, want 201 {\"id\":1,\"text\":\"first in b\"}", code, body)
	}
}
