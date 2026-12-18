package api

import (
	"encoding/json"
	"errors"
	"example.com/pz3-http/internal/storage"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Handlers struct {
	Store *storage.MemoryStore
}

func NewHandlers(store *storage.MemoryStore) *Handlers {
	return &Handlers{Store: store}
}

// GET /tasks
func (h *Handlers) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.Store.List()
	// Поддержка простых фильтров через query: ?q=text
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q != "" {
		filtered := tasks[:0]
		for _, t := range tasks {
			if strings.Contains(strings.ToLower(t.Title), strings.ToLower(q)) {
				filtered = append(filtered, t)
			}
		}
		tasks = filtered
	}
	JSON(w, http.StatusOK, tasks)
}

type createTaskRequest struct {
	Title string `json:"title"`
}

// POST /tasks
func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if !decodeRequest(w, r, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		BadRequest(w, "title is required")
		return
	}
	if n := utf8.RuneCountInString(req.Title); n < 3 || n > 140 {
		JSON(w, http.StatusUnprocessableEntity, ErrorResponse{Error: "title must have 3 to 140 characters"})
		return
	}
	t := h.Store.Create(req.Title)
	JSON(w, http.StatusCreated, t)
}
func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	t, err := h.Store.Get(id)
	if errors.Is(err, storage.ErrNotFound) {
		NotFound(w, "task not found")
		return
	}
	JSON(w, http.StatusOK, t)
}
func (h *Handlers) PatchTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	var input struct {
		Done *bool `json:"done"`
	}
	if !decodeRequest(w, r, &input) {
		return
	}
	if input.Done == nil {
		BadRequest(w, "done is required")
		return
	}
	t, err := h.Store.SetDone(id, *input.Done)
	if errors.Is(err, storage.ErrNotFound) {
		NotFound(w, "task not found")
		return
	}
	JSON(w, http.StatusOK, t)
}
func (h *Handlers) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	if err := h.Store.Delete(id); errors.Is(err, storage.ErrNotFound) {
		NotFound(w, "task not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func taskID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		BadRequest(w, "invalid id")
		return 0, false
	}
	return id, true
}
func decodeRequest(w http.ResponseWriter, r *http.Request, target any) bool {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		JSON(w, http.StatusUnsupportedMediaType, ErrorResponse{Error: "Content-Type must be application/json"})
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(target); err != nil {
		BadRequest(w, "invalid JSON")
		return false
	}
	return true
}
