package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/Chernobyc/greddit/internal/users"
)

func lockAccount(ctx context.Context, q *sqlc.Queries, id int64) (sqlc.LockAccountRow, error) {
	row, err := q.LockAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, errCredentials
	}
	return row, err
}

func (s *Service) withAccount(ctx context.Context, id int64, token string, changeName bool, run func(context.Context, *sqlc.Queries, sqlc.LockAccountRow) error) error {
	return s.transact(ctx, func(ctx context.Context, q *sqlc.Queries) error {
		if changeName {
			if err := q.LockUsernames(ctx); err != nil {
				return err
			}
		}
		account, err := lockAccount(ctx, q, id)
		if err != nil {
			return err
		}
		active, err := q.IsActiveSession(ctx, sqlc.IsActiveSessionParams{UserID: id, TokenHash: sessionHash(token)})
		if err != nil {
			return err
		}
		if !active {
			return errCredentials
		}
		return run(ctx, q, account)
	})
}

func (s *Service) ChangePassword(ctx context.Context, id int64, token, current, password string) (string, time.Time, error) {
	if !validPassword(password) {
		return "", time.Time{}, errPasswordLength
	}
	var replacement string
	var expires time.Time
	err := s.withAccount(ctx, id, token, false, func(ctx context.Context, q *sqlc.Queries, account sqlc.LockAccountRow) error {
		if !VerifyPassword(account.PasswordHash, current) {
			return errCredentials
		}
		if err := replaceCredentials(ctx, q, id, password, account.RecoveryHash); err != nil {
			return err
		}
		var err error
		replacement, expires, err = createSession(ctx, q, id, "")
		return err
	})
	return replacement, expires, err
}

func (s *Service) Rename(ctx context.Context, id int64, token, password, username string) error {
	if !users.ValidUsername(username) {
		return errUsernameFormat
	}
	return s.withAccount(ctx, id, token, true, func(ctx context.Context, q *sqlc.Queries, account sqlc.LockAccountRow) error {
		if !VerifyPassword(account.PasswordHash, password) {
			return errCredentials
		}
		rows, err := q.RenameUser(ctx, sqlc.RenameUserParams{ID: id, Username: username})
		if err != nil {
			return err
		}
		if rows == 0 {
			return errUsernameTaken
		}
		return q.RetireUsername(ctx, sqlc.RetireUsernameParams{Username: account.Username})
	})
}

func (s *Service) Delete(ctx context.Context, id int64, token, password string) error {
	return s.withAccount(ctx, id, token, true, func(ctx context.Context, q *sqlc.Queries, account sqlc.LockAccountRow) error {
		if !VerifyPassword(account.PasswordHash, password) {
			return errCredentials
		}
		if err := q.RetireUsername(ctx, sqlc.RetireUsernameParams{Username: account.Username, AccountDeleted: true}); err != nil {
			return err
		}
		return q.DeleteUser(ctx, id)
	})
}

func (s *Service) Recover(ctx context.Context, username, code, password string) (string, int64, error) {
	if !validPassword(password) {
		return "", 0, errPasswordLength
	}
	digest := sessionHash(code)
	if !users.ValidUsername(username) || digest == nil {
		return "", 0, errCredentials
	}
	user, err := s.queries.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, errCredentials
	}
	if err != nil {
		return "", 0, err
	}
	replacement, replacementDigest := NewRecoveryCode()
	err = s.transact(ctx, func(ctx context.Context, q *sqlc.Queries) error {
		account, err := lockAccount(ctx, q, user.ID)
		if err != nil {
			return err
		}
		if account.Username != username || subtle.ConstantTimeCompare(account.RecoveryHash, digest) != 1 {
			return errCredentials
		}
		return replaceCredentials(ctx, q, user.ID, password, replacementDigest)
	})
	if err != nil {
		return "", 0, err
	}
	return replacement, user.ID, nil
}

func replaceCredentials(ctx context.Context, q *sqlc.Queries, id int64, password string, recoveryHash []byte) error {
	if err := q.UpdateCredentials(ctx, sqlc.UpdateCredentialsParams{
		ID: id, PasswordHash: HashPassword(password), RecoveryHash: recoveryHash,
	}); err != nil {
		return err
	}
	return q.DeleteUserSessions(ctx, id)
}
