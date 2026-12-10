// Package app wires Greddit's HTTP routes and middleware around the database pool.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/Chernobyc/greddit/web/views/pages"
)

// NewHTTPHandler builds the handler used by the server and integration tests.
func NewHTTPHandler(pool *pgxpool.Pool, logger *slog.Logger) (http.Handler, error) {
	queries := sqlc.New(pool)
	service, err := auth.NewService(queries)
	if err != nil {
		return nil, err
	}
	accounts := auth.NewHandler(service)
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
	e.Use(accounts.LoadUser)
	accounts.RegisterRoutes(e)
	e.GET("/", func(c *echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
		defer cancel()

		count, err := queries.CountUsers(ctx)
		if err != nil {
			logger.Error("could not count users")
			return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка базы данных")
		}

		c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		return pages.Home(count, auth.CurrentUser(c).Username).Render(ctx, c.Response())
	})

	return http.NewCrossOriginProtection().Handler(e), nil
}
