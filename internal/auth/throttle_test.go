package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestPasswordCapacity(t *testing.T) {
	handler := NewHandler(nil, false, nil)
	e := echo.New()
	ctx, cancel := context.WithCancel(t.Context())
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/login", nil)
	c := e.NewContext(request, httptest.NewRecorder())
	var slots [4]func()
	for i := range slots {
		release, err := handler.passwordSlot(c)
		if err != nil {
			t.Fatal(err)
		}
		slots[i] = release
	}
	defer func() {
		for _, release := range slots[1:] {
			release()
		}
	}()
	other := e.NewContext(httptest.NewRequest(http.MethodPost, "/login", nil), httptest.NewRecorder())
	cancel()
	_, err := handler.passwordSlot(other)
	var status *echo.HTTPError
	if !errors.As(err, &status) || status.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 while work is still in progress, got %v", err)
	}
	slots[0]()
	release, err := handler.passwordSlot(other)
	if err != nil {
		t.Fatal(err)
	}
	release()
}
