package main

import (
	"example.com/mirea/notes"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := http.Server{Addr: addr, Handler: notes.Handler(notes.Memory(), "/api/v1/notes"), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("notes API on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
