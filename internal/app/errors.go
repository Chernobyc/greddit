package app

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v5"

	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/Chernobyc/greddit/internal/securitylog"
)

var errHandlerPanic = errors.New("handler panicked")

func recoverHandler(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) (err error) {
		defer func() {
			if value := recover(); value != nil {
				if value == http.ErrAbortHandler {
					panic(value)
				}
				err = errHandlerPanic
			}
		}()
		return next(c)
	}
}

func httpErrorHandler(logger *slog.Logger) echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		if err == errRequestDeadline || err == auth.ErrPasswordCapacity {
			var public *echo.HTTPError
			if errors.As(err, &public) {
				writeHTTPError(c, public.Code, public.Message)
			}
			return
		}
		status := http.StatusInternalServerError
		var errorStatus echo.HTTPStatusCoder
		if errors.As(err, &errorStatus) && errorStatus.StatusCode() >= 400 && errorStatus.StatusCode() <= 599 {
			status = errorStatus.StatusCode()
		}
		if status < 500 {
			message := http.StatusText(status)
			var public *echo.HTTPError
			if errors.As(err, &public) && public.Message != "" {
				message = public.Message
			}
			writeHTTPError(c, status, message)
			return
		}

		r := c.Request()
		reason := "unexpected_error"
		var pgErr *pgconn.PgError
		attrs := []slog.Attr{
			slog.String("request_id", securitylog.RequestID(r.Context())),
			slog.String("method", securitylog.Method(r)),
			slog.String("route", c.RouteInfo().Path),
			slog.Int("status", status),
		}
		switch {
		case errors.Is(err, errHandlerPanic):
			reason = "panic"
		case errors.As(err, &pgErr):
			reason = "database_error"
			if validSQLState(pgErr.Code) {
				attrs = append(attrs, slog.String("sqlstate", pgErr.Code))
			}
		}
		logger.LogAttrs(r.Context(), slog.LevelError, "request_error", append(attrs, slog.String("reason", reason))...)
		if !committed(c) {
			c.Response().Header().Set("Cache-Control", "no-store")
			writeHTTPError(c, status, "The request could not be completed. Try again later.")
		}
	}
}

func committed(c *echo.Context) bool {
	response, _ := echo.UnwrapResponse(c.Response())
	return response != nil && response.Committed
}

func writeHTTPError(c *echo.Context, status int, message string) {
	if committed(c) {
		return
	}
	// A disconnected client cannot receive a second error response.
	if c.Request().Method == http.MethodHead {
		_ = c.NoContent(status)
		return
	}
	_ = c.JSON(status, map[string]string{"message": message})
}

func validSQLState(code string) bool {
	if len(code) != 5 {
		return false
	}
	for _, c := range code {
		if (c < '0' || c > '9') && (c < 'A' || c > 'Z') {
			return false
		}
	}
	return true
}
