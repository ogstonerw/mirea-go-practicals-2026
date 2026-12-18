package main

import (
	"errors"
	"example.com/pz7-redis/internal/cache"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	c := cache.New(addr)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /set", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		value := r.URL.Query().Get("value")
		if key == "" || value == "" {
			http.Error(w, "key and value required", http.StatusBadRequest)
			return
		}
		err := c.Set(r.Context(), key, value, 10*time.Second)
		if err != nil {
			http.Error(w, "Redis is unavailable", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintf(w, "OK: %s=%s (TTL 10s)", key, value)
	})
	mux.HandleFunc("GET /get", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}
		val, err := c.Get(r.Context(), key)
		if errors.Is(err, redis.Nil) {
			http.Error(w, "key not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Redis is unavailable", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintf(w, "VALUE: %s=%s", key, val)
	})
	mux.HandleFunc("GET /ttl", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}
		ttl, err := c.TTL(r.Context(), key)
		if err != nil {
			http.Error(w, "Redis is unavailable", http.StatusServiceUnavailable)
			return
		}
		seconds := ttl.Seconds()
		// Драйвер сохраняет отрицательные коды Redis как -1ns и -2ns.
		if ttl < 0 {
			seconds = float64(ttl)
		}
		fmt.Fprintf(w, "TTL for %s: %.0f seconds", key, seconds)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	httpAddr := "127.0.0.1:" + port
	log.Println("Listening on", httpAddr)
	server := &http.Server{Addr: httpAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
