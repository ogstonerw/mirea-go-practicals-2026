package integration

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/mirea/notes"
	"example.com/mirea/pz16-integration/internal/repo"
	"github.com/lib/pq"
)

func setup(t *testing.T) (*httptest.Server, *sql.DB) {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("set TEST_DB_DSN to run PostgreSQL integration tests")
	}
	parsed, err := url.Parse(dsn)
	if err != nil || parsed.Path != "/notes_test" {
		t.Fatal("TEST_DB_DSN must target the dedicated notes_test database")
	}
	admin, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	var bytes [8]byte
	if _, err = rand.Read(bytes[:]); err != nil {
		t.Fatal(err)
	}
	schema := "pz16_" + hex.EncodeToString(bytes[:])
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+pq.QuoteIdentifier(schema)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+pq.QuoteIdentifier(schema)+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()
	db, err := sql.Open("postgres", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store := repo.Postgres{DB: db}
	if err = store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err = store.Migrate(ctx); err != nil {
		t.Fatalf("migration is not idempotent: %v", err)
	}
	srv := httptest.NewServer(notes.Handler(store, "/notes"))
	t.Cleanup(srv.Close)
	return srv, db
}
func request(t *testing.T, s *httptest.Server, method, path, body string, want int, dest any) {
	t.Helper()
	req, err := http.NewRequest(method, s.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	client := s.Client()
	client.Timeout = 5 * time.Second
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != want {
		t.Fatalf("%s %s => %d, want %d: %s", method, path, resp.StatusCode, want, data)
	}
	if dest != nil {
		if !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
			t.Fatal("expected JSON")
		}
		if err = json.Unmarshal(data, dest); err != nil {
			t.Fatal(err)
		}
	} else if want == 204 && len(data) != 0 {
		t.Fatal("204 response must have an empty body")
	}
	t.Logf("%s %s => %d", method, path, want)
}
func TestCreateListAndRead(t *testing.T) {
	s, db := setup(t)
	var n, read notes.Note
	var list []notes.Note
	request(t, s, "GET", "/notes", "", 200, &list)
	if list == nil || len(list) != 0 {
		t.Fatalf("expected empty array, got %+v", list)
	}
	request(t, s, "POST", "/notes", `{"title":"  Go  ","content":"integration"}`, 201, &n)
	if n.ID < 1 || n.Title != "Go" || n.Content != "integration" || n.CreatedAt.IsZero() {
		t.Fatalf("invalid result: %+v", n)
	}
	uri := fmt.Sprintf("/notes/%d", n.ID)
	request(t, s, "GET", uri, "", 200, &read)
	request(t, s, "GET", "/notes", "", 200, &list)
	if read.ID != n.ID || read.Title != n.Title || len(list) != 1 || list[0].ID != n.ID {
		t.Fatal("stored note differs from response")
	}
	var content string
	if err := db.QueryRow("SELECT content FROM notes WHERE id=$1", n.ID).Scan(&content); err != nil || content != "integration" {
		t.Fatalf("inserted row: %q, %v", content, err)
	}
}
func TestUpdateDeleteAndMissing(t *testing.T) {
	s, db := setup(t)
	var n, updated notes.Note
	request(t, s, "POST", "/notes", `{"title":"Before","content":"first"}`, 201, &n)
	uri := fmt.Sprintf("/notes/%d", n.ID)
	request(t, s, "PUT", uri, `{"title":"After","content":"second"}`, 200, &updated)
	var title string
	if err := db.QueryRow("SELECT title FROM notes WHERE id=$1", n.ID).Scan(&title); err != nil || title != "After" || updated.Title != title || !updated.UpdatedAt.After(n.UpdatedAt) {
		t.Fatalf("update row=%q err=%v response=%+v", title, err, updated)
	}
	request(t, s, "DELETE", uri, "", 204, nil)
	var problem map[string]string
	request(t, s, "GET", uri, "", 404, &problem)
	if problem["error"] == "" {
		t.Fatal("missing error body")
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM notes").Scan(&count); err != nil || count != 0 {
		t.Fatalf("post-delete count=%d, %v", count, err)
	}
}
func TestInvalidRequestsDoNotWrite(t *testing.T) {
	s, db := setup(t)
	var problem map[string]string
	request(t, s, "GET", "/notes/x", "", 400, &problem)
	request(t, s, "POST", "/notes", `{"title":" "}`, 400, &problem)
	request(t, s, "POST", "/notes", `{"title":`, 400, &problem)
	if problem["error"] == "" {
		t.Fatal("missing error body")
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM notes").Scan(&count); err != nil || count != 0 {
		t.Fatalf("invalid payload changed count=%d, %v", count, err)
	}
}
