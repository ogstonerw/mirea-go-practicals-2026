package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"sort"
	"sync"
	"time"

	"example.com/mirea/pz14-sql/internal/experiment"
)

var keys = []int64{1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000, 10000, 11000, 12000, 13000, 14000, 15000}

func main() {
	dsn := os.Getenv("DB_DSN")
	target, err := url.Parse(dsn)
	if err != nil || target.Path != "/notes_test" {
		log.Fatal("DB_DSN must target the dedicated notes_test database")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := run(ctx, db); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, db *sql.DB) error {
	if err := experiment.Seed(ctx, db); err != nil {
		return err
	}
	fmt.Println("BASELINE")
	if err := experiment.Plans(ctx, db, nil); err != nil {
		return err
	}
	baseline, err := experiment.Page(ctx, db, nil)
	if err != nil {
		return err
	}
	if err = phase(db, nil, 4); err != nil {
		return err
	}
	if err = experiment.AddIndexes(ctx, db); err != nil {
		return err
	}
	cursor, err := experiment.PageCursor(ctx, db)
	if err != nil {
		return err
	}
	fast, err := experiment.Page(ctx, db, &cursor)
	if err != nil {
		return err
	}
	if !slices.Equal(fast, baseline) {
		return fmt.Errorf("offset and keyset pages differ")
	}
	batch, err := experiment.Batch(ctx, db, keys, true)
	if err != nil {
		return err
	}
	if !slices.Equal(batch, keys) {
		return fmt.Errorf("batch and per-ID queries differ")
	}
	fmt.Println("PASS: optimized queries return the same IDs")
	fmt.Println("OPTIMIZED")
	if err = experiment.Plans(ctx, db, &cursor); err != nil {
		return err
	}
	if err = phase(db, &cursor, 4); err != nil {
		return err
	}
	return phase(db, &cursor, 12)
}
func phase(db *sql.DB, cursor *experiment.Cursor, pool int) error {
	db.SetMaxOpenConns(pool)
	db.SetMaxIdleConns(min(pool, 6))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		result(w, func() ([]int64, error) { return experiment.Page(r.Context(), db, cursor) })
	})
	mux.HandleFunc("GET /notes/batch", func(w http.ResponseWriter, r *http.Request) {
		result(w, func() ([]int64, error) { return experiment.Batch(r.Context(), db, keys, cursor != nil) })
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 5 * time.Second
	for _, route := range []string{"/notes", "/notes/batch"} {
		if !request(client, srv.URL+route) {
			return fmt.Errorf("warm-up failed at %s", route)
		}
		before := db.Stats()
		stats := measure(client, srv.URL+route)
		after := db.Stats()
		fmt.Printf("pool=%d route=%s requests=%d rps=%.1f p95=%s p99=%s errors=%d wait_count=%d\n",
			pool, route, len(stats.times), float64(len(stats.times))/stats.wall.Seconds(), stats.p(95), stats.p(99),
			stats.failures, after.WaitCount-before.WaitCount)
		if stats.failures > 0 {
			return fmt.Errorf("request failures at %s", route)
		}
	}
	return nil
}
func result(w http.ResponseWriter, query func() ([]int64, error)) {
	data, err := query()
	if err != nil {
		log.Print(err)
		http.Error(w, "query failed", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(data); err != nil {
		log.Print(err)
	}
}
func request(client *http.Client, uri string) bool {
	resp, err := client.Get(uri)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return err == nil && resp.StatusCode == 200
}

type sample struct {
	time time.Duration
	ok   bool
}
type measurement struct {
	times    []time.Duration
	wall     time.Duration
	failures int
}

func (m measurement) p(percent int) time.Duration {
	return m.times[(len(m.times)*percent+99)/100-1].Round(time.Microsecond)
}
func measure(client *http.Client, uri string) measurement {
	const workers = 12
	const perWorker = 20
	results := make(chan sample, workers*perWorker)
	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				begin := time.Now()
				ok := request(client, uri)
				results <- sample{time.Since(begin), ok}
			}
		}()
	}
	wg.Wait()
	close(results)
	report := measurement{wall: time.Since(start), times: make([]time.Duration, 0, workers*perWorker)}
	for s := range results {
		report.times = append(report.times, s.time)
		if !s.ok {
			report.failures++
		}
	}
	sort.Slice(report.times, func(i, j int) bool { return report.times[i] < report.times[j] })
	return report
}
