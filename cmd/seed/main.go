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
		logger.Info("demo data created")
	} else {
		logger.Info("demo data already exists")
	}
}

func run(ctx context.Context) (bool, error) {
	cfg, err := config.Load()
	if err != nil {
		return false, err
	}
	if !isLocalDemoDatabase(cfg.DatabaseURL) {
		return false, errors.New("DATABASE_URL must point to the local Compose Greddit database with its demo credentials")
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return false, errors.New("invalid demo database connection settings")
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, errors.New("could not connect to the local demo database")
	}
	defer tx.Rollback(context.Background())

	queries := sqlc.New(tx)
	if err := queries.LockDemoSeed(ctx); err != nil {
		return false, err
	}
	exists, err := existingDemo(ctx, queries)
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}
	if err := seedDemo(ctx, queries); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

func isLocalDemoDatabase(dsn string) bool {
	target, err := url.Parse(dsn)
	if err != nil || target.Scheme != "postgres" || target.Path != "/greddit" ||
		target.RawQuery != "sslmode=disable" || target.Fragment != "" || target.User == nil {
		return false
	}

	switch target.Hostname() {
	case "localhost", "127.0.0.1", "::1", "db":
	default:
		return false
	}

	port, err := strconv.ParseUint(target.Port(), 10, 16)
	if err != nil || port == 0 {
		return false
	}
	password, _ := target.User.Password()
	return target.User.Username() == "greddit" && password == "greddit_local"
}
