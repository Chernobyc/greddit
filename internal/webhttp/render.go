// Package webhttp contains helpers shared by HTTP handlers.
package webhttp

import (
	"bytes"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
)

// Render writes an HTML component with the given status after rendering succeeds.
func Render(c *echo.Context, status int, component templ.Component) error {
	var body bytes.Buffer
	if err := component.Render(c.Request().Context(), &body); err != nil {
		return err
	}
	c.Response().Header().Add("Vary", "Cookie")
	return c.HTMLBlob(status, body.Bytes())
}
