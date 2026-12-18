package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"example.com/mirea/notes"
	_ "example.com/mirea/pz12-swagger/docs"
	swagger "github.com/swaggo/http-swagger/v2"
)

// @title Notes API
// @version 1.0
// @description CRUD for a collection of notes.
// @BasePath /api/v1
func main() {
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	mux := http.NewServeMux()
	mux.Handle("GET /docs/", swagger.Handler(swagger.URL("/docs/doc.json")))
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/index.html", http.StatusFound)
	})
	mux.Handle("/", notes.Handler(notes.Memory(), "/api/v1/notes"))
	srv := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Swagger UI on http://%s/docs", addr)
	log.Fatal(srv.ListenAndServe())
}
