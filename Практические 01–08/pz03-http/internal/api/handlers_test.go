package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/pz3-http/internal/storage"
)

func TestCreateTask(t *testing.T) {
	h := NewHandlers(storage.NewMemoryStore())
	cases := []struct {
		name string
		body string
		want int
	}{
		{"valid task", `{"title":"Buy milk"}`, http.StatusCreated},
		{"malformed JSON", `{"title":`, http.StatusBadRequest},
		{"empty title", `{"title":""}`, http.StatusBadRequest},
		{"short title", `{"title":"ab"}`, http.StatusUnprocessableEntity},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.CreateTask(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
			if tc.want == http.StatusCreated {
				var task storage.Task
				if err := json.NewDecoder(rec.Body).Decode(&task); err != nil {
					t.Fatal(err)
				}
				if task.ID <= 0 || task.Title != "Buy milk" || task.Done {
					t.Fatalf("unexpected task: %+v", task)
				}
			}
		})
	}
}

func TestGetTaskNotFound(t *testing.T) {
	h := NewHandlers(storage.NewMemoryStore())
	req := httptest.NewRequest(http.MethodGet, "/tasks/99", nil)
	req.SetPathValue("id", "99")
	rec := httptest.NewRecorder()
	h.GetTask(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}
