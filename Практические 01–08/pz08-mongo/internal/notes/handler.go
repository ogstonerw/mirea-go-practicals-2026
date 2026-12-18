package notes

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/mongo"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Handler struct{ repo *Repo }

func NewHandler(r *Repo) *Handler { return &Handler{repo: r} }
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.create)
	r.Get("/{id}", h.get)
	r.Patch("/{id}", h.patch)
	r.Delete("/{id}", h.del)
	return r
}
func reqCtx(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 5*time.Second)
}
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in)
	in.Title = strings.TrimSpace(in.Title)
	if err != nil || in.Title == "" {
		writeJSON(w, 400, map[string]string{"error": "invalid_json_or_title"})
		return
	}
	c, cancel := reqCtx(r)
	defer cancel()
	n, err := h.repo.Create(c, in.Title, in.Content)
	if err != nil {
		writeRepoError(w, err)
		return
	}
	writeJSON(w, 201, n)
}
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	c, cancel := reqCtx(r)
	defer cancel()
	n, err := h.repo.ByID(c, id)
	if err != nil {
		writeRepoError(w, err)
		return
	}
	writeJSON(w, 200, n)
}
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	skip, _ := strconv.ParseInt(r.URL.Query().Get("skip"), 10, 64)
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	if skip < 0 {
		skip = 0
	}
	c, cancel := reqCtx(r)
	defer cancel()
	items, err := h.repo.List(c, q, limit, skip)
	if err != nil {
		writeRepoError(w, err)
		return
	}
	writeJSON(w, 200, items)
}
func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var in struct {
		Title   *string `json:"title"`
		Content *string `json:"content"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_json"})
		return
	}
	if in.Title == nil && in.Content == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "empty_patch"})
		return
	}
	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_title"})
			return
		}
		in.Title = &title
	}
	c, cancel := reqCtx(r)
	defer cancel()
	n, err := h.repo.Update(c, id, in.Title, in.Content)
	if err != nil {
		writeRepoError(w, err)
		return
	}
	writeJSON(w, 200, n)
}
func (h *Handler) del(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	c, cancel := reqCtx(r)
	defer cancel()
	if err := h.repo.Delete(c, id); err != nil {
		writeRepoError(w, err)
		return
	}
	w.WriteHeader(204)
}
func writeRepoError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	case mongo.IsDuplicateKeyError(err):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "title_already_exists"})
	case errors.Is(err, context.DeadlineExceeded):
		writeJSON(w, http.StatusGatewayTimeout, map[string]string{"error": "database_timeout"})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "database_error"})
	}
}
