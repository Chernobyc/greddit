// Package auth handles account registration, password verification, and server-side sessions.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/Chernobyc/greddit/internal/users"
)

const (
	minPasswordChars = 8
	maxPasswordBytes = 72
	sessionTokenSize = 32
	sessionTTL       = 7 * 24 * time.Hour
)

var (
	errUsernameFormat = errors.New("invalid username format")
	errPasswordLength = errors.New("invalid password length")
	errUsernameTaken  = errors.New("username already taken")
	errCredentials    = errors.New("invalid credentials")
)

// User identifies a signed-in account using only its public fields.
type User struct {
	ID       int64
	Username string
}

// Service implements account and session operations backed by PostgreSQL.
type Service struct {
	queries   *sqlc.Queries
	dummyHash []byte
}

// NewService prepares the account service and its fallback password hash.
func NewService(queries *sqlc.Queries) (*Service, error) {
	// Use a bcrypt comparison even when the username has no matching user.
	hash, err := bcrypt.GenerateFromPassword([]byte("unused password"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &Service{queries: queries, dummyHash: hash}, nil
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

// Login verifies credentials and returns a fresh session token and expiry.
// If previousToken identifies an existing session, login revokes it atomically.
func (s *Service) Login(ctx context.Context, username, password, previousToken string) (string, time.Time, error) {
	if !users.ValidUsername(username) || len(password) > maxPasswordBytes {
		return "", time.Time{}, errCredentials
	}

	user, err := s.queries.GetUserByUsername(ctx, username)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return "", time.Time{}, errCredentials
	case err != nil:
		return "", time.Time{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", time.Time{}, errCredentials
	}

	var rawToken [sessionTokenSize]byte
	rand.Read(rawToken[:])
	hash := sha256.Sum256(rawToken[:])
	expires := time.Now().Add(sessionTTL)
	if err := s.queries.CreateSession(ctx, sqlc.CreateSessionParams{
		TokenHash:         hash[:],
		UserID:            user.ID,
		ExpiresAt:         pgtype.Timestamptz{Time: expires, Valid: true},
		PreviousTokenHash: sessionHash(previousToken),
	}); err != nil {
		return "", time.Time{}, err
	}
	return base64.RawURLEncoding.EncodeToString(rawToken[:]), expires, nil
}

// SessionUser resolves an active token. A missing, invalid, or expired token
// returns the zero User and a nil error.
func (s *Service) SessionUser(ctx context.Context, token string) (User, error) {
	hash := sessionHash(token)
	if hash == nil {
		return User{}, nil
	}
	row, err := s.queries.GetSessionUser(ctx, hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, nil
	}
	return User{ID: row.ID, Username: row.Username}, err
}

// Logout revokes the session identified by token. It is safe to call again
// after the session has already been revoked.
func (s *Service) Logout(ctx context.Context, token string) error {
	hash := sessionHash(token)
	if hash == nil {
		return nil
	}
	return s.queries.DeleteSession(ctx, hash)
}

func sessionHash(token string) []byte {
	if len(token) != base64.RawURLEncoding.EncodedLen(sessionTokenSize) {
		return nil
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil {
		return nil
	}
	hash := sha256.Sum256(raw)
	return hash[:]
}
