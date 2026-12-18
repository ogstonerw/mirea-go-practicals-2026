package notes

import (
	"example.com/mirea/notes/internal/core"
	httpapi "example.com/mirea/notes/internal/http"
	"example.com/mirea/notes/internal/repo"
	"net/http"
)

type Note = core.Note
type Input = core.Input
type Repository = core.Repository

var ErrNotFound = core.ErrNotFound

func Memory() Repository { return repo.NewMemory() }
func Handler(store Repository, prefix string) http.Handler {
	return httpapi.Handler{Service: core.Service{Store: store}}.Routes(prefix)
}
