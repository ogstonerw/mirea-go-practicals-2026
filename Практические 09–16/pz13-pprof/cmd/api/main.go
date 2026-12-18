package main

import (
	"example.com/mirea/pz13-pprof/internal/work"
	"fmt"
	"log"
	"net/http"
	"net/http/pprof"
	"os"
	"time"
)

func main() {
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /debug/pprof/", pprof.Index)
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("GET /debug/pprof/heap", pprof.Handler("heap").ServeHTTP)
	mux.HandleFunc("GET /debug/pprof/goroutine", pprof.Handler("goroutine").ServeHTTP)
	mux.Handle("GET /work", handler("recursive", work.Recursive))
	mux.Handle("GET /work/fast", handler("iterative", work.Iterative))
	server := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("profiling server on %s", addr)
	log.Fatal(server.ListenAndServe())
}
func handler(name string, fib func(int) int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		result := fib(38)
		elapsed := time.Since(start)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("X-Compute-Nanoseconds", fmt.Sprint(elapsed.Nanoseconds()))
		fmt.Fprintln(w, result)
		if r.URL.Query().Get("trace") == "1" {
			log.Printf("%s Fib(38): %s", name, elapsed)
		}
	})
}
