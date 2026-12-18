package experiment

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"
)

const pageSize = 20
const offset = 45000
const pageOrder = " ORDER BY created_at DESC,id DESC"
const offsetSQL = "SELECT id FROM pz14_notes" + pageOrder + " OFFSET $1 LIMIT $2"
const keysetSQL = "SELECT id FROM pz14_notes WHERE (created_at,id)<($1,$2)" + pageOrder + " LIMIT $3"
const searchSQL = "SELECT id,title FROM pz14_notes WHERE to_tsvector('simple',title) @@ plainto_tsquery('simple',$1)"

type Cursor struct {
	Time time.Time
	ID   int64
}

func Seed(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
 CREATE TABLE IF NOT EXISTS pz14_notes(id bigint PRIMARY KEY,title text NOT NULL,body text NOT NULL,created_at timestamptz NOT NULL);
 DROP INDEX IF EXISTS pz14_notes_cursor_idx;
 DROP INDEX IF EXISTS pz14_notes_search_idx;
 INSERT INTO pz14_notes
 SELECT i, CASE WHEN i%1000=0 THEN 'redis notes' ELSE 'standard notes' END,
 repeat('x',100), timestamptz '2025-01-01 00:00:00Z' + i * interval '1 second'
 FROM generate_series(1,75000) i ON CONFLICT (id) DO NOTHING;
 ANALYZE pz14_notes;`)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO pz14_notes VALUES($1,$2,$3,$4) ON CONFLICT (id) DO NOTHING`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	if _, err = stmt.ExecContext(ctx, 75001, "prepared insert", "parameterized", time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)); err != nil {
		return err
	}
	return tx.Commit()
}
func AddIndexes(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
 CREATE INDEX pz14_notes_cursor_idx ON pz14_notes (created_at DESC,id DESC);
 CREATE INDEX pz14_notes_search_idx ON pz14_notes USING gin (to_tsvector('simple',title));
 ANALYZE pz14_notes;`)
	return err
}
func PageCursor(ctx context.Context, db *sql.DB) (Cursor, error) {
	var c Cursor
	err := db.QueryRowContext(ctx, "SELECT created_at,id FROM pz14_notes"+pageOrder+" OFFSET $1 LIMIT 1", offset-1).Scan(&c.Time, &c.ID)
	return c, err
}

func Page(ctx context.Context, db *sql.DB, cursor *Cursor) ([]int64, error) {
	if cursor == nil {
		return ids(ctx, db, offsetSQL, offset, pageSize)
	}
	return ids(ctx, db, keysetSQL, cursor.Time, cursor.ID, pageSize)
}
func Batch(ctx context.Context, db *sql.DB, keys []int64, optimized bool) ([]int64, error) {
	if optimized {
		return ids(ctx, db, "SELECT id FROM pz14_notes WHERE id=ANY($1) ORDER BY id", pq.Array(keys))
	}
	out := make([]int64, 0, len(keys))
	for _, key := range keys {
		var id int64
		if err := db.QueryRowContext(ctx, "SELECT id FROM pz14_notes WHERE id=$1", key).Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}
func ids(ctx context.Context, db *sql.DB, query string, args ...any) ([]int64, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, rows.Err()
}
func Plans(ctx context.Context, db *sql.DB, cursor *Cursor) error {
	if cursor == nil {
		if err := explain(ctx, db, "Large OFFSET", offsetSQL, offset, pageSize); err != nil {
			return err
		}
	} else if err := explain(ctx, db, "Keyset", keysetSQL, cursor.Time, cursor.ID, pageSize); err != nil {
		return err
	}
	return explain(ctx, db, "Title full-text search", searchSQL, "redis")
}
func explain(ctx context.Context, db *sql.DB, name, query string, args ...any) error {
	rows, err := db.QueryContext(ctx, "EXPLAIN (ANALYZE, BUFFERS) "+query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	fmt.Println(name)
	for rows.Next() {
		var line string
		if err = rows.Scan(&line); err != nil {
			return err
		}
		fmt.Println(line)
	}
	return rows.Err()
}
