Go's standard library ships a production-grade HTTP server; many Go services use nothing else. Everything revolves around one interface:

```go
type Handler interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}
```

`r` is the request (method, URL, headers, `r.Body`); you write the response to `w`. `http.HandlerFunc` turns a plain function with that signature into a `Handler`, which is why most handlers are just functions or methods.

## Routing

`http.ServeMux` dispatches requests to handlers. Since Go 1.22 a pattern can include the **method** and **wildcards**:

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /items", listItems)
mux.HandleFunc("POST /items", createItem)
mux.HandleFunc("GET /items/{id}", getItem)

func getItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id") // always a string; convert it yourself
	...
}
```

The mux answers what you did not register: 404 for an unknown path and **405 Method Not Allowed** for a known path with another method. A server is `http.ListenAndServe(":8080", mux)`; this lesson does not need one.

## Writing a response

The order matters: **headers, then status, then body**.

```go
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusCreated) // 201
json.NewEncoder(w).Encode(item)
```

Once the status is written, later header changes are ignored, and the first `Write` without an explicit `WriteHeader` sends 200. So "set the content type after writing the error" silently does nothing. A small `writeJSON(w, status, v)` helper keeps every handler right. After writing an error, `return`: the handler does not end by itself.

## Handlers run concurrently

The server runs every request in its own goroutine. Any state shared between requests, like an in-memory store, needs a mutex. Keep that state in a struct and register its methods as handlers (`mux.HandleFunc("GET /items", s.list)`), rather than in package-level variables: then every server, and every test, gets its own store.

To read a JSON body, decode straight from the stream: `json.NewDecoder(r.Body).Decode(&in)`. A body that does not decode is the client's fault: 400 Bad Request.

## Testing without a network

`net/http/httptest` calls handlers directly, no ports, no sockets:

```go
req := httptest.NewRequest("GET", "/items/7", nil)
rec := httptest.NewRecorder()
handler.ServeHTTP(rec, req)
// rec.Code is the status, rec.Body the body, rec.Header() the headers
```

That is fast, deterministic, and exactly what the checker of this lesson does.

## Assignment

In `notes.go`, make `NewServer() http.Handler` serve a small notes API. Each call returns a server with its own, empty store; ids start at 1.

- `GET /notes`: 200 and all notes in creation order, as a JSON array (`[]` when empty, not `null`).
- `POST /notes` with body `{"text":"buy milk"}`: 201 and the new note, `{"id":1,"text":"buy milk"}`. Invalid JSON or an empty (or missing) `text`: 400.
- `GET /notes/{id}`: 200 and the note, or 404 when there is no note with that id (also for an id that is not a number).
- Other methods on `/notes`: 405 (the mux does this for you).

Every response has `Content-Type: application/json`, and errors have the body `{"error":"<message>"}`.
