package main

import (
	"context"
	"database/sql"
	"time"
)

// Task — модель для сканирования результатов SELECT
type Task struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
}
type Repo struct {
	DB *sql.DB
}

func NewRepo(db *sql.DB) *Repo { return &Repo{DB: db} }

// CreateTask — параметризованный INSERT с возвратом id
func (r *Repo) CreateTask(ctx context.Context, title string) (int, error) {
	var id int
	const q = `INSERT INTO tasks (title) VALUES ($1) RETURNING id;`
	err := r.DB.QueryRowContext(ctx, q, title).Scan(&id)
	return id, err
}

// ListTasks — базовый SELECT всех задач (демо для занятия)
func (r *Repo) ListTasks(ctx context.Context) ([]Task, error) {
	return r.list(ctx, `SELECT id, title, done, created_at FROM tasks ORDER BY id`)
}

func (r *Repo) ListDone(ctx context.Context, done bool) ([]Task, error) {
	return r.list(ctx, `SELECT id, title, done, created_at FROM tasks WHERE done = $1 ORDER BY id`, done)
}

func (r *Repo) FindByID(ctx context.Context, id int) (*Task, error) {
	var task Task
	err := r.DB.QueryRowContext(ctx, `SELECT id, title, done, created_at FROM tasks WHERE id = $1`, id).
		Scan(&task.ID, &task.Title, &task.Done, &task.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *Repo) CreateMany(ctx context.Context, titles []string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, title := range titles {
		if _, err := tx.ExecContext(ctx, `INSERT INTO tasks (title) VALUES ($1)`, title); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *Repo) list(ctx context.Context, query string, args ...any) ([]Task, error) {
	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
