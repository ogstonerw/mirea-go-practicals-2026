package repo

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"example.com/mirea/notes"
	_ "github.com/lib/pq"
)

//go:embed migrate.sql
var migration string

type Postgres struct{ DB *sql.DB }

var _ notes.Repository = Postgres{}

const columns = "id,title,content,created_at,updated_at"

func (s Postgres) Migrate(ctx context.Context) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, migration); err != nil {
		return err
	}
	return tx.Commit()
}

type row interface{ Scan(...any) error }

func scan(r row) (notes.Note, error) {
	var n notes.Note
	err := r.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return notes.Note{}, notes.ErrNotFound
	}
	return n, err
}
func (s Postgres) List(ctx context.Context) ([]notes.Note, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT "+columns+" FROM notes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]notes.Note, 0)
	for rows.Next() {
		n, err := scan(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}
func (s Postgres) Get(ctx context.Context, id int64) (notes.Note, error) {
	return scan(s.DB.QueryRowContext(ctx, "SELECT "+columns+" FROM notes WHERE id=$1", id))
}
func (s Postgres) Create(ctx context.Context, in notes.Input) (notes.Note, error) {
	return scan(s.DB.QueryRowContext(ctx, "INSERT INTO notes(title,content) VALUES($1,$2) RETURNING "+columns, in.Title, in.Content))
}
func (s Postgres) Update(ctx context.Context, id int64, in notes.Input) (notes.Note, error) {
	return scan(s.DB.QueryRowContext(ctx, "UPDATE notes SET title=$2,content=$3 WHERE id=$1 RETURNING "+columns, id, in.Title, in.Content))
}
func (s Postgres) Delete(ctx context.Context, id int64) error {
	result, err := s.DB.ExecContext(ctx, "DELETE FROM notes WHERE id=$1", id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return notes.ErrNotFound
	}
	return nil
}
