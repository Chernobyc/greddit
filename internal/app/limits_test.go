package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
)

func TestRequestBodyLimit(t *testing.T) {
	e := echo.New()
	e.Use(requestBodyLimit)
	e.POST("/", func(c *echo.Context) error { return c.NoContent(http.StatusOK) })
	for _, size := range []int{maxRequestBody, maxRequestBody + 1} {
		for _, streamed := range []bool{false, true} {
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat("x", size)))
			if streamed {
				r.ContentLength = -1
			}
			w := httptest.NewRecorder()
			e.ServeHTTP(w, r)
			want := http.StatusOK
			if size > maxRequestBody {
				want = http.StatusRequestEntityTooLarge
			}
			if w.Code != want {
				t.Errorf("size %d, streamed %t: got %d, want %d", size, streamed, w.Code, want)
			}
		}
	}
}

func TestRequestDeadlineCancelsWork(t *testing.T) {
	e := echo.New()
	e.Use(requestDeadline(time.Millisecond))
	e.GET("/", func(c *echo.Context) error {
		ctx := c.Request().Context()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
			t.Error("handler did not receive cancellation")
			return nil
		}
	})
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got status %d, want 503", w.Code)
	}
}
