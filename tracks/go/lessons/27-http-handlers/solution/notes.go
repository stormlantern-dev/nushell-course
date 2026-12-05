package notes

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

// Note is one note. In JSON: {"id":1,"text":"buy milk"}.
type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

type server struct {
	mu    sync.Mutex
	notes []Note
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
	s := &server{notes: []Note{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", s.list)
	mux.HandleFunc("POST /notes", s.create)
	mux.HandleFunc("GET /notes/{id}", s.get)
	return mux
}

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.notes)
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if in.Text == "" {
		writeError(w, http.StatusBadRequest, "text is empty")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := Note{ID: len(s.notes) + 1, Text: in.Text}
	s.notes = append(s.notes, n)
	writeJSON(w, http.StatusCreated, n)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil || id < 1 || id > len(s.notes) {
		writeError(w, http.StatusNotFound, "no such note")
		return
	}
	writeJSON(w, http.StatusOK, s.notes[id-1])
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
