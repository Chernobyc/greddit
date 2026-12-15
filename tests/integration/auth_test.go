//go:build integration

package integration

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/Chernobyc/greddit/internal/app"
)

func TestRegistration(t *testing.T) {
	pool := startDatabase(t)
	send := testBrowser(t, pool)

	credentials := url.Values{"username": {"alice"}, "password": {"test password"}}
	expectResponse(t, send(http.MethodGet, "/register", nil, nil, false), http.StatusOK, "")
	expectResponse(t, send(http.MethodPost, "/register", credentials, nil, false), http.StatusSeeOther, "/")
	expectResponse(t, send(http.MethodPost, "/register", credentials, nil, false), http.StatusUnprocessableEntity, "")

	longPassword := strings.Repeat("é", 37)
	invalid := url.Values{"username": {"another_user"}, "password": {longPassword}}
	invalidRegistration := send(http.MethodPost, "/register", invalid, nil, false)
	expectResponse(t, invalidRegistration, http.StatusUnprocessableEntity, "")
	if strings.Contains(invalidRegistration.Body.String(), longPassword) {
		t.Fatal("registration error page redisplayed the password")
	}
}

type browser func(method, path string, form url.Values, cookie *http.Cookie, crossSite bool, headers ...http.Header) *httptest.ResponseRecorder

func testBrowser(t *testing.T, pool *pgxpool.Pool) browser {
	t.Helper()
	handler, err := app.NewHTTPHandler(pool, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return func(method, path string, form url.Values, cookie *http.Cookie, crossSite bool, headers ...http.Header) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "http://localhost:8080"+path, strings.NewReader(form.Encode()))
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		if crossSite {
			req.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		for _, header := range headers {
			for key, values := range header {
				req.Header[http.CanonicalHeaderKey(key)] = values
			}
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}
}

func startDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()

	container, err := postgres.Run(ctx, "postgres:17.9", postgres.BasicWaitStrategies())
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	migrator, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS("../../migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Up(ctx); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func expectResponse(t *testing.T, response *httptest.ResponseRecorder, status int, location string) {
	t.Helper()
	if got := response.Header().Get("Location"); response.Code != status || got != location {
		t.Fatalf("got status %d and Location %q, want %d and %q", response.Code, got, status, location)
	}
}
