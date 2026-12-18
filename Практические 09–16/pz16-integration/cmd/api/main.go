package main

import (
	"context"
	"database/sql"
	"example.com/mirea/notes"
	"example.com/mirea/pz16-integration/internal/repo"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is required")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	store := repo.Postgres{DB: db}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = store.Migrate(ctx)
	cancel()
	if err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := http.Server{Addr: addr, Handler: notes.Handler(store, "/notes"), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("PostgreSQL notes API on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
