package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"greddit/internal/config"
	"greddit/internal/database/sqlc"
	"greddit/web/views/pages"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return errors.New("invalid database configuration")
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = pool.Ping(pingCtx)
	cancel()
	if err != nil {
		return errors.New("database connection failed")
	}

	queries := sqlc.New(pool)
	e := echo.New()
	e.Logger = logger
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:    true,
		LogRoutePath: true,
		LogStatus:    true,
		LogLatency:   true,
		HandleError:  true,
		LogValuesFunc: func(_ *echo.Context, values middleware.RequestLoggerValues) error {
			logger.Info("request", "method", values.Method, "route", values.RoutePath,
				"status", values.Status, "duration", values.Latency)
			return nil
		},
	}))
	e.Use(middleware.Recover())
	e.GET("/", func(c *echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
		defer cancel()

		count, err := queries.CountUsers(ctx)
		if err != nil {
			logger.Error("could not count users")
			return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка базы данных")
		}

		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return pages.Home(count).Render(ctx, c.Response())
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           http.NewCrossOriginProtection().Handler(e),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() { errCh <- server.ListenAndServe() }()

	logger.Info("listening", "addr", cfg.HTTPAddr)
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		defer server.Close()
		return server.Shutdown(shutdownCtx)
	}
}
