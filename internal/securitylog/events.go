// Package securitylog records security decisions with request correlation.
package securitylog

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
)

type requestKey struct{}
type accountKey struct{}

type requestLog struct {
	id     string
	logger *slog.Logger
}

func WithRequest(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := requestLog{id: rand.Text(), logger: logger}
		w.Header().Set("X-Request-ID", log.id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestKey{}, log)))
	})
}

func RequestID(ctx context.Context) string {
	log, _ := ctx.Value(requestKey{}).(requestLog)
	return log.id
}

func Method(r *http.Request) string {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodOptions, http.MethodTrace, http.MethodConnect:
		return r.Method
	default:
		return "other"
	}
}

func Event(c *echo.Context, event, outcome, reason string, accountID int64) {
	if accountID == 0 {
		accountID, _ = c.Request().Context().Value(accountKey{}).(int64)
	}
	record(c.Request(), c.RouteInfo().Path, event, outcome, reason, accountID)
}

func SetAccount(c *echo.Context, id int64) {
	if id > 0 {
		r := c.Request()
		c.SetRequest(r.WithContext(context.WithValue(r.Context(), accountKey{}, id)))
	}
}

func CrossOriginDenied(r *http.Request) {
	record(r, "", "cross_origin", "denied", "untrusted_origin", 0)
}

func record(r *http.Request, route, event, outcome, reason string, accountID int64) {
	log, ok := r.Context().Value(requestKey{}).(requestLog)
	if !ok {
		return
	}
	attrs := []slog.Attr{
		slog.String("request_id", log.id), slog.String("method", Method(r)),
		slog.String("event", event), slog.String("outcome", outcome),
	}
	if route != "" {
		attrs = append(attrs, slog.String("route", route))
	}
	if reason != "" {
		attrs = append(attrs, slog.String("reason", reason))
	}
	if accountID > 0 {
		attrs = append(attrs, slog.Int64("account_id", accountID))
	}
	log.logger.LogAttrs(r.Context(), slog.LevelInfo, "security_event", attrs...)
}
