package app

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// NewHTTPHandler registers the application routes.
func NewHTTPHandler(logger *slog.Logger) http.Handler {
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
		return c.String(http.StatusOK, "Greddit")
	})
	return e
}
