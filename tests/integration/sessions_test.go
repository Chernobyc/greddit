//go:build integration

package integration

import (
	"errors"
	"testing"
	"time"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestSessionStore(t *testing.T) {
	ctx := t.Context()
	pool := startDatabase(t)
	queries := sqlc.New(pool)
	var id int64
	if err := pool.QueryRow(ctx, "INSERT INTO users (username, password_hash) VALUES ('alice', 'unused') RETURNING id").Scan(&id); err != nil {
		t.Fatal(err)
	}
	create := func(hash, previous []byte, expires time.Time) {
		t.Helper()
		err := queries.CreateSession(ctx, sqlc.CreateSessionParams{
			TokenHash: hash, UserID: id, PreviousTokenHash: previous,
			ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	missing := func(hash []byte) {
		t.Helper()
		if _, err := queries.GetSessionUser(ctx, hash); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("expected no session, got %v", err)
		}
	}
	now := time.Now()
	first, second, expired := []byte{1}, []byte{2}, []byte{3}
	create(first, nil, now.Add(time.Hour))
	user, err := queries.GetSessionUser(ctx, first)
	if err != nil || user.ID != id || user.Username != "alice" {
		t.Fatalf("unexpected session user %+v: %v", user, err)
	}
	create(second, first, now.Add(time.Hour))
	missing(first)
	if _, err := queries.GetSessionUser(ctx, second); err != nil {
		t.Fatal(err)
	}
	create(expired, nil, now.Add(-time.Hour))
	missing(expired)
	if err := queries.DeleteSession(ctx, second); err != nil {
		t.Fatal(err)
	}
	missing(second)
}
