package service

import (
	"errors"
	"strings"
)

var ErrNotFound = errors.New("user not found")
var ErrInvalidEmail = errors.New("email is empty")

type User struct {
	ID    int64
	Email string
}
type Repository interface{ ByEmail(string) (User, error) }
type Service struct{ Repo Repository }

func (s Service) FindIDByEmail(email string) (int64, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return 0, ErrInvalidEmail
	}
	u, err := s.Repo.ByEmail(email)
	if err != nil {
		return 0, err
	}
	return u.ID, nil
}
