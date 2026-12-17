// Package database provides the application's database operation budget.
package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
)

const OperationTimeout = 5 * time.Second

// WithTimeout applies a deadline covering pool acquisition and result reading.
func WithTimeout(db sqlc.DBTX) sqlc.DBTX {
	return timedDB{db: db, timeout: OperationTimeout}
}

type timedDB struct {
	db      sqlc.DBTX
	timeout time.Duration
}

func (d timedDB) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()
	return d.db.Exec(ctx, query, args...)
}

func (d timedDB) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	rows, err := d.db.Query(ctx, query, args...)
	if err != nil {
		cancel()
		return rows, err
	}
	return timedRows{Rows: rows, cancel: cancel}, nil
}

func (d timedDB) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	return timedRow{Row: d.db.QueryRow(ctx, query, args...), cancel: cancel}
}

type timedRows struct {
	pgx.Rows
	cancel context.CancelFunc
}

func (r timedRows) Close() {
	defer r.cancel()
	r.Rows.Close()
}

type timedRow struct {
	pgx.Row
	cancel context.CancelFunc
}

func (r timedRow) Scan(dest ...any) error {
	defer r.cancel()
	return r.Row.Scan(dest...)
}
