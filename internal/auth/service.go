// Package auth handles account registration.
package auth

import (
	"context"
	"errors"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/Chernobyc/greddit/internal/users"
)

const (
	minPasswordChars = 8
	maxPasswordBytes = 72
)

var (
	errUsernameFormat = errors.New("invalid username format")
	errPasswordLength = errors.New("invalid password length")
	errUsernameTaken  = errors.New("username already taken")
)

// Service implements registration backed by PostgreSQL.
type Service struct {
	queries *sqlc.Queries
}

// NewService connects registration to the database.
func NewService(queries *sqlc.Queries) *Service {
	return &Service{queries: queries}
}

// Register validates the username and password and stores a bcrypt hash.
func (s *Service) Register(ctx context.Context, username, password string) error {
	if !users.ValidUsername(username) {
		return errUsernameFormat
	}
	if len(password) > maxPasswordBytes || utf8.RuneCountInString(password) < minPasswordChars {
		return errPasswordLength
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	rows, err := s.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Username:     username,
		PasswordHash: string(hash),
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return errUsernameTaken
	}
	return nil
}
