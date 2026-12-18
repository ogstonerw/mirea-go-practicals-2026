package core

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrNotFound = errors.New("note not found")
var ErrInvalid = errors.New("title must contain 1–200 characters")

type Note struct {
	ID        int64     `json:"id" example:"1"`
	Title     string    `json:"title" example:"Go notes"`
	Content   string    `json:"content" example:"Study REST and CRUD"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type Input struct {
	Title   string `json:"title" example:"Go notes" minLength:"1" maxLength:"200"`
	Content string `json:"content" example:"Study REST and CRUD"`
}
type NoteCreate Input
type NoteUpdate Input

type Repository interface {
	List(context.Context) ([]Note, error)
	Get(context.Context, int64) (Note, error)
	Create(context.Context, Input) (Note, error)
	Update(context.Context, int64, Input) (Note, error)
	Delete(context.Context, int64) error
}
type Service struct{ Store Repository }

func (s Service) List(ctx context.Context) ([]Note, error)        { return s.Store.List(ctx) }
func (s Service) Get(ctx context.Context, id int64) (Note, error) { return s.Store.Get(ctx, id) }
func (s Service) Create(ctx context.Context, in Input) (Note, error) {
	in.Title = strings.TrimSpace(in.Title)
	if !validTitle(in.Title) {
		return Note{}, ErrInvalid
	}
	return s.Store.Create(ctx, in)
}
func (s Service) Update(ctx context.Context, id int64, in Input) (Note, error) {
	in.Title = strings.TrimSpace(in.Title)
	if !validTitle(in.Title) {
		return Note{}, ErrInvalid
	}
	return s.Store.Update(ctx, id, in)
}
func (s Service) Delete(ctx context.Context, id int64) error { return s.Store.Delete(ctx, id) }
func validTitle(title string) bool                           { return title != "" && utf8.RuneCountInString(title) <= 200 }
