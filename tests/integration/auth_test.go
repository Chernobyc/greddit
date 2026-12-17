//go:build integration

package integration

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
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
	expectResponse(t, send(http.MethodPost, "/register", credentials, nil, false), http.StatusOK, "")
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
	handler := testHandler(t, pool, false)
	return func(method, path string, form url.Values, cookie *http.Cookie, crossSite bool, headers ...http.Header) *httptest.ResponseRecorder {
		t.Helper()
		var guestCookie *http.Cookie
		if method == http.MethodPost {
			tokenPage := rawWebRequest(handler, http.MethodGet, "/login", nil, cookie, nil, false)
			form = withCSRF(form, csrfValue(t, tokenPage.Body.String()))
			guestCookie = guestCSRFCookie(tokenPage.Result())
		}
		return rawWebRequest(handler, method, path, form, cookie, guestCookie, crossSite, headers...)
	}
}

func testHandler(t *testing.T, pool *pgxpool.Pool, secure bool) http.Handler {
	t.Helper()
	handler, err := app.NewHTTPHandler(pool, slog.New(slog.NewTextHandler(io.Discard, nil)), secure, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func rawWebRequest(handler http.Handler, method, path string, form url.Values, session, guest *http.Cookie, crossSite bool, headers ...http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "http://localhost:8080"+path, strings.NewReader(form.Encode()))
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if session != nil {
		req.AddCookie(session)
	}
	if guest != nil {
		req.AddCookie(guest)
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
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func guestCSRFCookie(response *http.Response) *http.Cookie {
	for _, cookie := range response.Cookies() {
		if cookie.Name == "greddit_csrf" || cookie.Name == "__Host-greddit_csrf" {
			return cookie
		}
	}
	return nil
}

func csrfValue(t *testing.T, html string) string {
	t.Helper()
	_, tail, ok := strings.Cut(html, `name="_csrf" value="`)
	value, _, closed := strings.Cut(tail, `"`)
	if !ok || !closed || value == "" {
		t.Error("response lacks a CSRF token")
	}
	return value
}

func withCSRF(form url.Values, token string) url.Values {
	values := make(url.Values, len(form)+1)
	for key, value := range form {
		values[key] = value
	}
	values.Set("_csrf", token)
	return values
}

func signInUser(t *testing.T, send browser, username string) *http.Cookie {
	t.Helper()
	form := url.Values{"username": {username}, "password": {"test password phrase"}}
	expectResponse(t, send(http.MethodPost, "/register", form, nil, false), http.StatusOK, "")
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

func TestAccountChanges(t *testing.T) {
	pool := startDatabase(t)
	send := testBrowser(t, pool)
	const password = "test password phrase"
	const first = "first_demo_user"
	const second = "second_demo_user"
	form := url.Values{"username": {first}, "password": {password}}
	registration := send(http.MethodPost, "/register", form, nil, false)
	expectResponse(t, registration, http.StatusOK, "")
	code := displayedRecoveryCode(t, registration)
	if len(registration.Result().Cookies()) != 0 {
		t.Fatal("registration issued a session cookie")
	}

	login := func(username, password string) *http.Cookie {
		t.Helper()
		response := send(http.MethodPost, "/login", url.Values{"username": {username}, "password": {password}}, nil, false)
		expectResponse(t, response, http.StatusSeeOther, "/")
		return responseCookie(t, response)
	}
	firstCookie, otherCookie := login(first, password), login(first, password)
	unrelated := signInUser(t, send, "unrelated")
	expectResponse(t, send(http.MethodPost, "/logout-all", nil, firstCookie, false), http.StatusSeeOther, "/")
	for _, cookie := range []*http.Cookie{firstCookie, otherCookie} {
		expectResponse(t, send(http.MethodGet, "/account", nil, cookie, false), http.StatusSeeOther, "/login")
	}
	expectResponse(t, send(http.MethodGet, "/account", nil, unrelated, false), http.StatusOK, "")

	firstCookie, otherCookie = login(first, password), login(first, password)
	const changed = "a different password"
	change := url.Values{"current_password": {"incorrect"}, "new_password": {changed}}
	expectResponse(t, send(http.MethodPost, "/account/password", change, firstCookie, false), http.StatusUnprocessableEntity, "")
	expectResponse(t, send(http.MethodGet, "/account", nil, otherCookie, false), http.StatusOK, "")
	change.Set("current_password", password)
	update := send(http.MethodPost, "/account/password", change, firstCookie, false)
	expectResponse(t, update, http.StatusSeeOther, "/account")
	for _, cookie := range []*http.Cookie{firstCookie, otherCookie} {
		expectResponse(t, send(http.MethodGet, "/account", nil, cookie, false), http.StatusSeeOther, "/login")
	}
	expectResponse(t, send(http.MethodPost, "/login", form, nil, false), http.StatusUnprocessableEntity, "")
	firstCookie = responseCookie(t, update)

	expectResponse(t, send(http.MethodPost, "/communities", url.Values{"slug": {"lifecycle"}}, firstCookie, false), http.StatusSeeOther, "/r/lifecycle")
	post := send(http.MethodPost, "/r/lifecycle/posts", url.Values{"title": {"Saved post"}, "body": {"Retained text"}}, firstCookie, false)
	path := post.Header().Get("Location")
	reply := send(http.MethodPost, path+"/comments", url.Values{"body": {"Another author’s reply"}}, unrelated, false)
	ownComment := send(http.MethodPost, path+"/comments", url.Values{"body": {"Original author comment"}}, firstCookie, false)
	expectResponse(t, ownComment, http.StatusSeeOther, ownComment.Header().Get("Location"))
	if reply.Code != http.StatusSeeOther {
		t.Fatalf("creating reply received %d", reply.Code)
	}
	rename := url.Values{"current_password": {changed}, "username": {second}}
	expectResponse(t, send(http.MethodPost, "/account/username", rename, firstCookie, false), http.StatusSeeOther, "/account")
	expectResponse(t, send(http.MethodGet, "/u/"+first, nil, nil, false), http.StatusNotFound, "")
	expectResponse(t, send(http.MethodPost, "/register", form, nil, false), http.StatusUnprocessableEntity, "")
	if !strings.Contains(send(http.MethodGet, path, nil, nil, false).Body.String(), "u/"+second) {
		t.Fatal("post does not show the renamed author")
	}

	reset := url.Values{"username": {second}, "code": {code}, "new_password": {password}}
	responses := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { responses <- send(http.MethodPost, "/recover", reset, nil, false) }()
	}
	success, rejected := <-responses, <-responses
	if success.Code != http.StatusOK {
		success, rejected = rejected, success
	}
	expectResponse(t, success, http.StatusOK, "")
	expectResponse(t, rejected, http.StatusUnprocessableEntity, "")
	newCode := displayedRecoveryCode(t, success)
	if newCode == code {
		t.Fatal("recovery code was not rotated")
	}
	expectResponse(t, send(http.MethodGet, "/account", nil, firstCookie, false), http.StatusSeeOther, "/login")
	reset.Set("code", newCode)
	secondReset := send(http.MethodPost, "/recover", reset, nil, false)
	expectResponse(t, secondReset, http.StatusOK, "")
	newCode = displayedRecoveryCode(t, secondReset)
	firstCookie = login(second, password)

	deletion := url.Values{"current_password": {password}, "confirm": {"yes"}}
	deletion.Set("current_password", "incorrect password")
	expectResponse(t, send(http.MethodPost, "/account/delete", deletion, firstCookie, false), http.StatusUnprocessableEntity, "")
	deletion.Set("current_password", password)
	expectResponse(t, send(http.MethodPost, "/account/delete", deletion, firstCookie, false), http.StatusSeeOther, "/")
	expectResponse(t, send(http.MethodPost, "/register", url.Values{"username": {second}, "password": {password}}, nil, false), http.StatusUnprocessableEntity, "")
	expectResponse(t, send(http.MethodGet, "/account", nil, firstCookie, false), http.StatusSeeOther, "/login")
	profile := send(http.MethodGet, "/u/"+second, nil, nil, false)
	expectResponse(t, profile, http.StatusNotFound, "")
	if !strings.Contains(profile.Body.String(), "Account deleted") {
		t.Fatal("deleted profile lacks status message")
	}
	retained := send(http.MethodGet, path, nil, nil, false)
	expectResponse(t, retained, http.StatusOK, "")
	for _, marker := range []string{"Deleted user", "Retained text", "Original author comment", "Another author", "u/unrelated"} {
		if !strings.Contains(retained.Body.String(), marker) {
			t.Errorf("deleted account's discussion lacks %q", marker)
		}
	}
	reset.Set("code", newCode)
	expectResponse(t, send(http.MethodPost, "/recover", reset, nil, false), http.StatusUnprocessableEntity, "")
	expectResponse(t, send(http.MethodGet, "/r/lifecycle", nil, nil, false), http.StatusOK, "")
}

func displayedRecoveryCode(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	const marker = `id="recovery-code" class="text-break">`
	_, tail, ok := strings.Cut(response.Body.String(), marker)
	code, _, closed := strings.Cut(tail, "</code>")
	if !ok || !closed || len(code) != 43 || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("expected a non-cacheable recovery code page")
	}
	return code
}

func TestSecureSessionCookies(t *testing.T) {
	pool := startDatabase(t)
	signInUser(t, testBrowser(t, pool), "tls_user")
	handler := testHandler(t, pool, true)
	server := httptest.NewTLSServer(handler)
	defer server.Close()
	client := server.Client()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client.Jar = jar
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	assertCookie := func(path string, values url.Values, expired bool) {
		t.Helper()
		page, err := client.Get(server.URL + "/login")
		if err != nil {
			t.Fatal(err)
		}
		body, readErr := io.ReadAll(page.Body)
		_ = page.Body.Close()
		if readErr != nil {
			t.Fatal(readErr)
		}
		if guest := guestCSRFCookie(page); guest != nil && (!guest.Secure || !guest.HttpOnly ||
			guest.Name != "__Host-greddit_csrf" || guest.Path != "/" || guest.Domain != "") {
			t.Fatal("incorrect HTTPS guest CSRF cookie")
		}
		response, err := client.PostForm(server.URL+path, withCSRF(values, csrfValue(t, string(body))))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusSeeOther || response.Header.Get("Location") != "/" {
			t.Fatalf("unexpected %s response: %s", path, response.Status)
		}
		cookies := response.Cookies()
		if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly ||
			cookies[0].SameSite != http.SameSiteLaxMode || (cookies[0].MaxAge < 0) != expired {
			t.Fatalf("incorrect session cookie policy for %s", path)
		}
	}
	values := url.Values{"username": {"tls_user"}, "password": {"test password phrase"}}
	assertCookie("/login", values, false)
	assertCookie("/login", values, false)
	assertCookie("/logout", nil, true)

	page := rawWebRequest(handler, http.MethodGet, "/login", nil, nil, nil, false)
	response := rawWebRequest(handler, http.MethodPost, "/login", withCSRF(values, csrfValue(t, page.Body.String())),
		nil, guestCSRFCookie(page.Result()), false, http.Header{"X-Forwarded-Proto": {"http"}})
	expectResponse(t, response, http.StatusSeeOther, "/")
	if !responseCookie(t, response).Secure {
		t.Fatal("upstream request downgraded cookie")
	}
}

func TestSessionIdleDeadline(t *testing.T) {
	pool := startDatabase(t)
	send := testBrowser(t, pool)
	cookie := signInUser(t, send, "idle_user")
	if _, err := pool.Exec(t.Context(), "UPDATE sessions SET last_active_at = now() - interval '24 hours'"); err != nil {
		t.Fatal(err)
	}
	expectResponse(t, send(http.MethodGet, "/account", nil, cookie, false), http.StatusOK, "")
	var refreshed bool
	if err := pool.QueryRow(t.Context(), "SELECT last_active_at > now() - interval '1 minute' FROM sessions").Scan(&refreshed); err != nil || !refreshed {
		t.Fatalf("idle deadline did not refresh: %v", err)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE sessions SET last_active_at = now() - interval '25 hours'"); err != nil {
		t.Fatal(err)
	}
	expectResponse(t, send(http.MethodGet, "/account", nil, cookie, false), http.StatusSeeOther, "/login")
}

func TestDemoSeedSignIn(t *testing.T) {
	pool := startDatabase(t)
	cfg := pool.Config()
	for range 2 {
		command := exec.CommandContext(t.Context(), "go", "run", "./cmd/seed", "--local-demo")
		command.Dir = "../.."
		command.Env = append(os.Environ(),
			"DATABASE_URL="+cfg.ConnString(),
			"POSTGRES_USER="+cfg.ConnConfig.User,
			"POSTGRES_PASSWORD="+cfg.ConnConfig.Password,
			"POSTGRES_DB="+cfg.ConnConfig.Database,
		)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("seed command failed: %v\n%s", err, output)
		}
	}
	send := testBrowser(t, pool)
	login := send(http.MethodPost, "/login",
		url.Values{"username": {"demo_alice"}, "password": {"greddit-demo-local"}}, nil, false)
	expectResponse(t, login, http.StatusSeeOther, "/")
	expectResponse(t, send(http.MethodGet, "/account", nil, responseCookie(t, login), false), http.StatusOK, "")
}
