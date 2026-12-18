package service

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

type stubRepo func(string) (User, error)

func (r stubRepo) ByEmail(email string) (User, error) { return r(email) }
func TestFindIDByEmail(t *testing.T) {
	t.Run("normalizes and finds", func(t *testing.T) {
		service := Service{Repo: stubRepo(func(email string) (User, error) {
			require.Equal(t, "learner@example.test", email)
			return User{ID: 7, Email: email}, nil
		})}
		id, err := service.FindIDByEmail(" LEARNER@example.test ")
		require.NoError(t, err)
		assert.EqualValues(t, 7, id)
	})
	t.Run("returns repository errors", func(t *testing.T) {
		offline := errors.New("offline")
		for _, want := range []error{ErrNotFound, offline} {
			service := Service{Repo: stubRepo(func(string) (User, error) { return User{}, want })}
			id, err := service.FindIDByEmail("missing@example.test")
			assert.ErrorIs(t, err, want)
			assert.Zero(t, id)
		}
	})
	t.Run("empty input does not call repository", func(t *testing.T) {
		service := Service{}
		_, err := service.FindIDByEmail("  ")
		assert.ErrorIs(t, err, ErrInvalidEmail)
	})
}
