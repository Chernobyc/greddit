// Package app wires Greddit's HTTP routes and middleware around the database pool.
package app

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/Chernobyc/greddit/internal/comments"
	"github.com/Chernobyc/greddit/internal/communities"
	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/Chernobyc/greddit/internal/posts"
	"github.com/Chernobyc/greddit/web/static"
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
	communityService := communities.NewService(queries)
	postService := posts.NewService(queries)
	commentService := comments.NewService(queries)

	communities.RegisterRoutes(e, communityService)
	posts.RegisterRoutes(e, postService, communityService, commentService)
	comments.RegisterRoutes(e, commentService)
	e.StaticFS("/static", static.Files)

	return http.NewCrossOriginProtection().Handler(e), nil
}
