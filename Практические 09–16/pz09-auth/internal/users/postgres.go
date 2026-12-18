package users

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

var ErrDuplicate = errors.New("email already registered")

type User struct {
	ID           int64  `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
}

type Store struct{ DB *sql.DB }

func (s Store) Migrate(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS pz09_users (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
 )`)
	return err
}

func (s Store) Create(ctx context.Context, email string, hash []byte) (User, error) {
	u := User{Email: email}
	err := s.DB.QueryRowContext(ctx, `INSERT INTO pz09_users(email,password_hash) VALUES($1,$2) RETURNING id`, email, string(hash)).Scan(&u.ID)
	var pg *pq.Error
	if errors.As(err, &pg) && pg.Code == "23505" {
		return User{}, ErrDuplicate
	}
	return u, err
}

func (s Store) ByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := s.DB.QueryRowContext(ctx, `SELECT id,email,password_hash FROM pz09_users WHERE email=$1`, email).Scan(&u.ID, &u.Email, &u.PasswordHash)
	return u, err
}
