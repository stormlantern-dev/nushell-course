package notes

import "net/http"

// Note is one note. In JSON: {"id":1,"text":"buy milk"}.
type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// NewServer returns a handler for an in-memory notes API. Each call
// returns a new, empty store; ids start at 1.
//
//	GET  /notes       200, all notes in creation order (a JSON array, [] when empty)
//	POST /notes       body {"text":"..."}: 201 and the new note; 400 for invalid
//	                  JSON or an empty text
//	GET  /notes/{id}  200 and the note, or 404 if there is no such note
//
// Every response is JSON with Content-Type application/json; errors are
// {"error":"<message>"}.
func NewServer() http.Handler {
	return http.NewServeMux()
}
