package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chernobyc/greddit/internal/config"
	"github.com/Chernobyc/greddit/internal/database/sqlc"
)

const demoTimeout = 30 * time.Second

func main() {
	localDemo := flag.Bool("local-demo", false, "Confirm that the target is the local Greddit demo database")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if !*localDemo || flag.NArg() != 0 {
		logger.Error("Pass --local-demo to seed the local Greddit database")
		os.Exit(1)
	}

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(signalCtx, demoTimeout)
	defer cancel()

	applied, err := run(ctx)
	if err != nil {
		logger.Error("demo seed failed", "error", err)
		os.Exit(1)
	}
	if applied {
		logger.Info("demo data applied")
	} else {
		logger.Info("demo loading already completed")
	}
}

func run(ctx context.Context) (bool, error) {
	cfg, err := config.Load()
	if err != nil {
		return false, err
	}
	expected, err := env.ParseAs[demoDBSettings]()
	if err != nil {
		return false, err
	}
	expected.User = "greddit_seed"
	database, err := localDemoPoolConfig(cfg.DatabaseURL, expected)
	if err != nil {
		return false, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, database)
	if err != nil {
		return false, errors.New("invalid demo database connection settings")
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, errors.New("could not connect to the local demo database")
	}
	defer func() {
		// Commit closes the transaction. Preserve any error from the seed operation.
		_ = tx.Rollback(context.Background())
	}()

	queries := sqlc.New(tx)
	if err := queries.LockDemoSeed(ctx); err != nil {
		return false, err
	}
	if err := queries.LockUsernames(ctx); err != nil {
		return false, err
	}
	completed, err := queries.DemoSeedCompleted(ctx)
	if err != nil || completed {
		return false, err
	}
	populated, err := queries.DemoDatabasePopulated(ctx)
	if err != nil {
		return false, err
	}
	if populated.Bool {
		return false, errors.New("demo loading requires an empty database")
	}
	now := time.Now()
	if err := seedDemo(ctx, queries, now); err != nil {
		return false, err
	}
	if err := seedExpansion(ctx, queries, now); err != nil {
		return false, err
	}
	if err := queries.RecordDemoSeedCompletion(ctx); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

type demoDBSettings struct {
	User     string `env:"-"`
	Password string `env:"SEED_DB_PASSWORD,required,notEmpty"`
	Database string `env:"POSTGRES_DB" envDefault:"greddit"`
}

var errDemoTarget = errors.New("DATABASE_URL must point to the local database configured for greddit_seed, POSTGRES_DB, and SEED_DB_PASSWORD")

func localDemoPoolConfig(dsn string, expected demoDBSettings) (*pgxpool.Config, error) {
	target, err := url.Parse(dsn)
	if err != nil || target.Scheme != "postgres" || target.RawQuery != "sslmode=disable" || target.Fragment != "" {
		return nil, errDemoTarget
	}

	host := target.Hostname()
	switch host {
	case "localhost", "127.0.0.1", "::1", "db":
	default:
		return nil, errDemoTarget
	}
	port, err := strconv.ParseUint(target.Port(), 10, 16)
	if err != nil || port == 0 {
		return nil, errDemoTarget
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errDemoTarget
	}
	conn := cfg.ConnConfig
	if conn.Host != host || conn.Port != uint16(port) || len(conn.Fallbacks) != 0 ||
		conn.User != expected.User || conn.Password != expected.Password || conn.Database != expected.Database {
		return nil, errDemoTarget
	}
	return cfg, nil
}
