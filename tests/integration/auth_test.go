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

func TestAccountLifecycle(t *testing.T) {
	pool := startDatabase(t)
	send := testBrowser(t, pool)

	credentials := url.Values{"username": {"alice"}, "password": {"test password phrase"}}
	expectResponse(t, send(http.MethodGet, "/register", nil, nil, false), http.StatusOK, "")
	expectResponse(t, send(http.MethodGet, "/login", nil, nil, false), http.StatusOK, "")
	expectResponse(t, send(http.MethodPost, "/register", credentials, nil, false), http.StatusSeeOther, "/login")
	expectResponse(t, send(http.MethodPost, "/register", credentials, nil, false), http.StatusUnprocessableEntity, "")

	longPassword := strings.Repeat("é", 129)
	invalid := url.Values{"username": {"another_user"}, "password": {longPassword}}
	invalidRegistration := send(http.MethodPost, "/register", invalid, nil, false)
	expectResponse(t, invalidRegistration, http.StatusUnprocessableEntity, "")
	if strings.Contains(invalidRegistration.Body.String(), longPassword) {
		t.Fatal("registration error page redisplayed the password")
	}
	badCredentials := url.Values{"username": {"alice"}, "password": {"wrong password"}}
	expectResponse(t, send(http.MethodPost, "/login", badCredentials, nil, false), http.StatusUnprocessableEntity, "")
	expectResponse(t, send(http.MethodPost, "/login", credentials, nil, true), http.StatusForbidden, "")

	login := send(http.MethodPost, "/login", credentials, nil, false)
	expectResponse(t, login, http.StatusSeeOther, "/")
	cookie := responseCookie(t, login)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" ||
		cookie.Secure || cookie.Expires.Before(time.Now()) {
		t.Fatal("session cookie has incorrect attributes")
	}
	home := send(http.MethodGet, "/", nil, cookie, false)
	expectResponse(t, home, http.StatusOK, "")
	if !strings.Contains(home.Body.String(), "u/alice") {
		t.Fatal("home page did not recognize the session")
	}

	secondLogin := send(http.MethodPost, "/login", credentials, cookie, false)
	expectResponse(t, secondLogin, http.StatusSeeOther, "/")
	replacement := responseCookie(t, secondLogin)
	if replacement.Value == cookie.Value {
		t.Fatal("login did not rotate the token")
	}
	expectResponse(t, send(http.MethodPost, "/logout", nil, cookie, false), http.StatusSeeOther, "/login")
	expectResponse(t, send(http.MethodPost, "/logout", nil, replacement, true), http.StatusForbidden, "")
	logout := send(http.MethodPost, "/logout", nil, replacement, false)
	expectResponse(t, logout, http.StatusSeeOther, "/")
	if responseCookie(t, logout).MaxAge >= 0 {
		t.Fatal("logout did not expire the session cookie")
	}
	expectResponse(t, send(http.MethodPost, "/logout", nil, replacement, false), http.StatusSeeOther, "/login")

	login = send(http.MethodPost, "/login", credentials, nil, false)
	expectResponse(t, login, http.StatusSeeOther, "/")
	cookie = responseCookie(t, login)
	if _, err := pool.Exec(t.Context(), "UPDATE sessions SET expires_at = now()"); err != nil {
		t.Fatal(err)
	}
	expectResponse(t, send(http.MethodPost, "/logout", nil, cookie, false), http.StatusSeeOther, "/login")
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

func signInUser(t *testing.T, send browser, username string) *http.Cookie {
	t.Helper()
	form := url.Values{"username": {username}, "password": {"test password phrase"}}
	expectResponse(t, send(http.MethodPost, "/register", form, nil, false), http.StatusSeeOther, "/login")
	response := send(http.MethodPost, "/login", form, nil, false)
	expectResponse(t, response, http.StatusSeeOther, "/")
	return responseCookie(t, response)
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

func responseCookie(t *testing.T, response *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == "greddit_session" {
			return cookie
		}
	}
	t.Fatal("response did not set a session cookie")
	return nil
}
