package main

import (
	"context"
	"example.com/pz8-mongo/internal/db"
	"example.com/pz8-mongo/internal/notes"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	_ = godotenv.Load()
	uri := getenv("MONGO_URI", "mongodb://root:secret@localhost:27017/?authSource=admin")
	dbName := getenv("MONGO_DB", "pz8")
	addr := getenv("HTTP_ADDR", "127.0.0.1:8080")
	deps, err := db.ConnectMongo(context.Background(), uri, dbName)
	if err != nil {
		log.Fatal("mongo connect:", err)
	}
	defer deps.Client.Disconnect(context.Background())
	repo, err := notes.NewRepo(deps.Database)
	if err != nil {
		log.Fatal("notes repo:", err)
	}
	h := notes.NewHandler(repo)
	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	r.Mount("/api/v1/notes", h.Routes())
	log.Println("listening on", addr)
	server := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second}
	if err := server.ListenAndServe(); err != nil {
		log.Print(err)
	}
}
func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
