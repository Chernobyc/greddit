package webhttp

import "github.com/labstack/echo/v5"

// IsHTMX reports whether HTMX initiated the request.
func IsHTMX(c *echo.Context) bool {
	return c.Request().Header.Get("HX-Request") == "true"
}
