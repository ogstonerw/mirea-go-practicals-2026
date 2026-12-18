package httpapi

import (
	"encoding/json"
	"errors"
	"example.com/mirea/notes/internal/core"
	"io"
	"log"
	"net/http"
	"strconv"
)

type Handler struct{ Service core.Service }
type ErrorBody struct {
	Error string `json:"error" example:"note not found"`
}

func (h Handler) Routes(prefix string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+prefix, h.List)
	mux.HandleFunc("POST "+prefix, h.Create)
	mux.HandleFunc("GET "+prefix+"/{id}", h.Get)
	mux.HandleFunc("PUT "+prefix+"/{id}", h.Update)
	mux.HandleFunc("DELETE "+prefix+"/{id}", h.Delete)
	return mux
}

// List godoc
// @Summary List notes
// @Produce json
// @Success 200 {array} core.Note
// @Router /notes [get]
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	value, err := h.Service.List(r.Context())
	respond(w, 200, value, err)
}

// Create godoc
// @Summary Create a note
// @Accept json
// @Produce json
// @Param note body core.NoteCreate true "New note"
// @Success 201 {object} core.Note
// @Failure 400 {object} ErrorBody
// @Router /notes [post]
func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	in, ok := input(w, r)
	if !ok {
		return
	}
	value, err := h.Service.Create(r.Context(), in)
	if err == nil {
		w.Header().Set("Location", r.URL.Path+"/"+strconv.FormatInt(value.ID, 10))
	}
	respond(w, 201, value, err)
}

// Get godoc
// @Summary Read a note
// @Produce json
// @Param id path int true "Note ID" minimum(1)
// @Success 200 {object} core.Note
// @Failure 400 {object} ErrorBody
// @Failure 404 {object} ErrorBody
// @Router /notes/{id} [get]
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	value, err := h.Service.Get(r.Context(), id)
	respond(w, 200, value, err)
}

// Update godoc
// @Summary Replace a note
// @Accept json
// @Produce json
// @Param id path int true "Note ID" minimum(1)
// @Param note body core.NoteUpdate true "Replacement note"
// @Success 200 {object} core.Note
// @Failure 400 {object} ErrorBody
// @Failure 404 {object} ErrorBody
// @Router /notes/{id} [put]
func (h Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	in, ok := input(w, r)
	if !ok {
		return
	}
	value, err := h.Service.Update(r.Context(), id, in)
	respond(w, 200, value, err)
}

// Delete godoc
// @Summary Delete a note
// @Param id path int true "Note ID" minimum(1)
// @Success 204
// @Failure 400 {object} ErrorBody
// @Failure 404 {object} ErrorBody
// @Router /notes/{id} [delete]
func (h Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	respond(w, 204, nil, h.Service.Delete(r.Context(), id))
}
func noteID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		send(w, 400, ErrorBody{"invalid note ID"})
		return 0, false
	}
	return id, true
}
func input(w http.ResponseWriter, r *http.Request) (core.Input, bool) {
	var value core.Input
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil || decoder.Decode(new(any)) != io.EOF {
		send(w, 400, ErrorBody{"invalid note JSON"})
		return core.Input{}, false
	}
	return value, true
}
func respond(w http.ResponseWriter, status int, value any, err error) {
	switch {
	case errors.Is(err, core.ErrInvalid):
		send(w, 400, ErrorBody{err.Error()})
	case errors.Is(err, core.ErrNotFound):
		send(w, 404, ErrorBody{err.Error()})
	case err != nil:
		log.Print(err)
		send(w, 500, ErrorBody{"internal error"})
	default:
		send(w, status, value)
	}
}
func send(w http.ResponseWriter, status int, value any) {
	if status == 204 {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Print(err)
	}
}
