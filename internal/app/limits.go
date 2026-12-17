package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

const (
	maxRequestBody = 128 * 1024
	handlerTimeout = 15 * time.Second
)

var errRequestDeadline = echo.NewHTTPError(http.StatusServiceUnavailable, "The request timed out. Try again shortly.")

func requestDeadline(timeout time.Duration) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			ctx, cancel := context.WithTimeout(c.Request().Context(), timeout)
			defer cancel()
			c.SetRequest(c.Request().WithContext(ctx))
			err := next(c)
			if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
				return errRequestDeadline
			}
			return err
		}
	}
}

// requestBodyLimit checks streamed lengths before handlers can mutate state,
// including endpoints that do not parse request bodies.
func requestBodyLimit(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		req := c.Request()
		if req.ContentLength > maxRequestBody {
			return echo.ErrStatusRequestEntityTooLarge
		}
		if req.ContentLength < 0 && req.Body != nil {
			reader := http.MaxBytesReader(c.Response(), req.Body, maxRequestBody)
			defer func() { _ = reader.Close() }()
			body, err := io.ReadAll(reader)
			var tooLarge *http.MaxBytesError
			switch {
			case errors.As(err, &tooLarge):
				return echo.ErrStatusRequestEntityTooLarge
			case err != nil:
				return echo.ErrBadRequest
			}
			req.Body = io.NopCloser(bytes.NewReader(body))
			req.ContentLength = int64(len(body))
		}
		return next(c)
	}
}
