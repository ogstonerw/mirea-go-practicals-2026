package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func comparePool(db *sql.DB) error {
	const queryCount = 24
	for _, size := range []int{2, 10} {
		db.SetMaxOpenConns(size)
		db.SetMaxIdleConns(min(size, 5))
		before := db.Stats()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		done := make(chan error, queryCount)
		start := time.Now()
		for i := 0; i < queryCount; i++ {
			go func() {
				_, err := db.ExecContext(ctx, "SELECT pg_sleep(0.02)")
				done <- err
			}()
		}
		var firstError error
		for i := 0; i < queryCount; i++ {
			if err := <-done; err != nil && firstError == nil {
				firstError = err
				cancel()
			}
		}
		cancel()
		if firstError != nil {
			return firstError
		}
		after := db.Stats()
		fmt.Printf("Pool max=%d: %d queries, wall=%s, idle=%d, waits=%d, total_wait=%s\n",
			size, queryCount, time.Since(start).Round(time.Millisecond), after.Idle,
			after.WaitCount-before.WaitCount, (after.WaitDuration - before.WaitDuration).Round(time.Millisecond))
	}
	return nil
}
