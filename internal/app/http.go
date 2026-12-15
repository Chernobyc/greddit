package app

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
)

// NewHTTPHandler registers the application routes.
func NewHTTPHandler(logger *slog.Logger) http.Handler {
	e := echo.New()
	e.Logger = logger
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Greddit")
	})
	return e
}
