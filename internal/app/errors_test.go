package app

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v5"

	"github.com/Chernobyc/greddit/internal/securitylog"
)

func TestUnexpectedHTTPFailures(t *testing.T) {
	const secret = "untrusted diagnostic value"
	for _, tt := range []struct {
		name, reason string
		handler      echo.HandlerFunc
		status       int
		body         string
	}{
		{"database", "database_error", func(*echo.Context) error {
			return &pgconn.PgError{Code: "23505", Detail: secret}
		}, http.StatusInternalServerError, "The request could not be completed"},
		{"panic", "panic", func(*echo.Context) error {
			panic(echo.NewHTTPError(http.StatusBadRequest, secret))
		}, http.StatusInternalServerError, "The request could not be completed"},
		{"committed", "unexpected_error", func(c *echo.Context) error {
			if err := c.String(http.StatusAccepted, "original response"); err != nil {
				return err
			}
			return errors.New(secret)
		}, http.StatusAccepted, "original response"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			e := echo.New()
			e.HTTPErrorHandler = httpErrorHandler(logger)
			e.Use(recoverHandler)
			e.GET("/test/:id", tt.handler)
			req := httptest.NewRequest(http.MethodGet, "/test/private?value=hidden", nil)
			req.Header.Set("X-Request-ID", "external-id")
			res := httptest.NewRecorder()
			securitylog.WithRequest(logger, e).ServeHTTP(res, req)

			if res.Code != tt.status || !strings.Contains(res.Body.String(), tt.body) {
				t.Fatalf("unexpected response %d: %s", res.Code, res.Body)
			}
			id := res.Header().Get("X-Request-ID")
			output := logs.String()
			if id == "" || id == "external-id" || !strings.Contains(output, `"request_id":"`+id+`"`) ||
				strings.Count(output, `"msg":"request_error"`) != 1 ||
				!strings.Contains(output, `"reason":"`+tt.reason+`"`) ||
				!strings.Contains(output, `"route":"/test/:id"`) {
				t.Fatalf("unexpected diagnostics: %s", output)
			}
			if tt.name == "database" && !strings.Contains(output, `"sqlstate":"23505"`) {
				t.Fatal("database error code missing")
			}
			for _, value := range []string{secret, "external-id", "/test/private", "value=hidden"} {
				if strings.Contains(output+res.Body.String(), value) {
					t.Fatal("unexpected data in response or logs")
				}
			}
		})
	}
}

func TestCrossOriginDenialHasRequestID(t *testing.T) {
	var logs bytes.Buffer
	handler, err := NewHTTPHandler(nil, slog.New(slog.NewJSONHandler(&logs, nil)), false, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/login?token=hidden", strings.NewReader("password=hidden"))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	id := res.Header().Get("X-Request-ID")
	if res.Code != http.StatusForbidden || id == "" || res.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("unexpected cross origin response: %d", res.Code)
	}
	output := logs.String()
	if !strings.Contains(output, `"event":"cross_origin"`) ||
		!strings.Contains(output, `"request_id":"`+id+`"`) || strings.Contains(output, "hidden") {
		t.Fatalf("unexpected cross origin log: %s", output)
	}
}
