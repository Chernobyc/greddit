// Package auth handles account credentials and server-side sessions.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chernobyc/greddit/internal/database"
	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/Chernobyc/greddit/internal/users"
)

const (
	sessionTokenSize = 32
	sessionTTL       = 7 * 24 * time.Hour
)

var (
	errUsernameFormat = errors.New("invalid username format")
	errPasswordLength = errors.New("invalid password length")
	errUsernameTaken  = errors.New("username already taken")
	errCredentials    = errors.New("invalid credentials")
)

type User struct {
	ID       int64
	Username string
}

type Service struct {
	pool      *pgxpool.Pool
	queries   *sqlc.Queries
	dummyHash string
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, queries: sqlc.New(database.WithTimeout(pool)), dummyHash: HashPassword("unused fallback password")}
}

func (s *Service) transact(ctx context.Context, run func(context.Context, *sqlc.Queries) error) error {
	ctx, cancel := context.WithTimeout(ctx, database.OperationTimeout)
	defer cancel()
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return run(ctx, s.queries.WithTx(tx))
	})
}

func (s *Service) Register(ctx context.Context, username, password string) (string, error) {
	if !users.ValidUsername(username) {
		return "", errUsernameFormat
	}
	if !validPassword(password) {
		return "", errPasswordLength
	}
	code, digest := NewRecoveryCode()
	hash := HashPassword(password)
	err := s.transact(ctx, func(ctx context.Context, q *sqlc.Queries) error {
		if err := q.LockUsernames(ctx); err != nil {
			return err
		}
		rows, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: username, PasswordHash: hash, RecoveryHash: digest})
		if err == nil && rows == 0 {
			return errUsernameTaken
		}
		return err
	})
	return code, err
}

func (s *Service) Login(ctx context.Context, username, password, previousToken string) (string, time.Time, int64, error) {
	if !users.ValidUsername(username) || !validPassword(password) {
		return "", time.Time{}, 0, errCredentials
	}
	user, err := s.queries.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = VerifyPassword(s.dummyHash, password)
		return "", time.Time{}, 0, errCredentials
	}
	if err != nil {
		return "", time.Time{}, 0, err
	}
	if !VerifyPassword(user.PasswordHash, password) {
		return "", time.Time{}, 0, errCredentials
	}
	var token string
	var expires time.Time
	err = s.transact(ctx, func(ctx context.Context, q *sqlc.Queries) error {
		current, err := lockAccount(ctx, q, user.ID)
		if err != nil {
			return err
		}
		if current.PasswordHash != user.PasswordHash || current.Username != username {
			return errCredentials
		}
		token, expires, err = createSession(ctx, q, user.ID, previousToken)
		return err
	})
	if err != nil {
		return "", time.Time{}, 0, err
	}
	return token, expires, user.ID, nil
}

func createSession(ctx context.Context, q *sqlc.Queries, userID int64, previousToken string) (string, time.Time, error) {
	token, digest := newToken()
	expires := time.Now().Add(sessionTTL)
	err := q.CreateSession(ctx, sqlc.CreateSessionParams{
		TokenHash: digest, UserID: userID, PreviousTokenHash: sessionHash(previousToken),
		ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	})
	return token, expires, err
}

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

func (s *Service) Logout(ctx context.Context, token string) error {
	hash := sessionHash(token)
	if hash == nil {
		return nil
	}
	return s.queries.DeleteSession(ctx, hash)
}

func (s *Service) LogoutAll(ctx context.Context, userID int64, token string) error {
	return s.withAccount(ctx, userID, token, false, func(ctx context.Context, q *sqlc.Queries, _ sqlc.LockAccountRow) error {
		return q.DeleteUserSessions(ctx, userID)
	})
}

func newToken() (string, []byte) {
	var raw [sessionTokenSize]byte
	rand.Read(raw[:])
	hash := sha256.Sum256(raw[:])
	return base64.RawURLEncoding.EncodeToString(raw[:]), hash[:]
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

// NewRecoveryCode creates an independent, single-use account recovery secret.
func NewRecoveryCode() (string, []byte) {
	return newToken()
}
