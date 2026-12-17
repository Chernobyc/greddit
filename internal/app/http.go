// Package app wires Greddit's HTTP routes and middleware around the database pool.
package app

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/internal/abuse"
	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/Chernobyc/greddit/internal/comments"
	"github.com/Chernobyc/greddit/internal/communities"
	"github.com/Chernobyc/greddit/internal/database"
	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/Chernobyc/greddit/internal/posts"
	"github.com/Chernobyc/greddit/internal/securitylog"
	"github.com/Chernobyc/greddit/internal/webhttp"
	"github.com/Chernobyc/greddit/web/static"
)

// NewHTTPHandler builds the handler used by the server and integration tests.
func NewHTTPHandler(pool *pgxpool.Pool, logger *slog.Logger, secureCookie bool, trustedProxies []string, csrfKey string) (http.Handler, error) {
	peers, err := abuse.ParseProxyTrust(trustedProxies)
	if err != nil {
		return nil, err
	}
	csrf, err := webhttp.NewCSRF(csrfKey, secureCookie)
	if err != nil {
		return nil, err
	}
	queries := sqlc.New(database.WithTimeout(pool))
	accounts := auth.NewHandler(auth.NewService(pool), secureCookie, peers)
	e := echo.New()
	e.Logger = logger
	e.HTTPErrorHandler = httpErrorHandler(logger)
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogLatency:  true,
		HandleError: true,
		LogValuesFunc: func(c *echo.Context, values middleware.RequestLoggerValues) error {
			r := c.Request()
			logger.InfoContext(r.Context(), "request", "request_id", securitylog.RequestID(r.Context()),
				"method", securitylog.Method(r), "route", c.RouteInfo().Path,
				"status", values.Status, "duration", values.Latency)
			return nil
		},
	}))
	e.Use(recoverHandler, requestDeadline(handlerTimeout), requestBodyLimit)
	e.Use(accounts.LoadUser, csrf.Middleware(auth.SessionBinding))
	accounts.RegisterRoutes(e)
	communityService := communities.NewService(queries)
	postService := posts.NewService(queries)
	commentService := comments.NewService(queries)

	interactions := auth.LimitAccount(abuse.New(60, time.Minute))
	communities.RegisterRoutes(e, communityService, auth.LimitAccount(abuse.New(5, time.Hour)), interactions)
	posts.RegisterRoutes(e, postService, communityService, commentService, auth.LimitAccount(abuse.New(10, 15*time.Minute)), interactions)
	comments.RegisterRoutes(e, commentService, auth.LimitAccount(abuse.New(30, 15*time.Minute)), interactions)
	e.StaticFS("/static", static.Files)

	origin := http.NewCrossOriginProtection()
	origin.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		securitylog.CrossOriginDenied(r)
		http.Error(w, "Cross-origin request denied.", http.StatusForbidden)
	}))
	return webhttp.SecurityHeaders(securitylog.WithRequest(logger, origin.Handler(e))), nil
}
