//go:build integration

package integration

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCSRFOnMutatingRoutes(t *testing.T) {
	var logs bytes.Buffer
	handler := testHandlerWithLogs(t, startDatabase(t), false, &logs)
	raw := func(method, path string, fields url.Values, session, guest *http.Cookie) *httptest.ResponseRecorder {
		return rawWebRequest(handler, method, path, fields, session, guest, false)
	}
	guestPage := raw(http.MethodGet, "/register", nil, nil, nil)
	guestCookie := guestCSRFCookie(guestPage.Result())
	if guestCookie == nil || !guestCookie.HttpOnly || guestCookie.Secure ||
		guestCookie.SameSite != http.SameSiteLaxMode || guestCookie.MaxAge != 1800 {
		t.Fatal("incorrect local guest cookie")
	}
	token := csrfValue(t, guestPage.Body.String())
	form := url.Values{"username": {"csrf_account"}, "password": {"ordinary csrf passphrase"}}
	for _, path := range []string{"/register", "/login", "/recover"} {
		expectResponse(t, raw(http.MethodPost, path, nil, nil, guestCookie), http.StatusForbidden, "")
	}
	invalid := raw(http.MethodPost, "/register", withCSRF(form, token+"x"), nil, guestCookie)
	expectResponse(t, invalid, http.StatusForbidden, "")
	expectEvent(t, logs.String(), invalid, "csrf", "denied")
	anotherGuest := raw(http.MethodGet, "/register", nil, nil, nil)
	expectResponse(t, raw(http.MethodPost, "/register", withCSRF(form, token), nil, guestCSRFCookie(anotherGuest.Result())), http.StatusForbidden, "")
	expectResponse(t, raw(http.MethodPost, "/register", withCSRF(form, token), nil, guestCookie), http.StatusOK, "")
	login := raw(http.MethodPost, "/login", withCSRF(form, token), nil, guestCookie)
	expectResponse(t, login, http.StatusSeeOther, "/")
	session := responseCookie(t, login)

	for _, path := range []string{
		"/logout", "/logout-all", "/account/password", "/account/username", "/account/delete",
		"/communities", "/r/example/subscribe", "/r/example/unsubscribe", "/r/example/posts",
		"/posts/1/edit", "/posts/1/delete", "/posts/1/vote", "/posts/1/comments",
		"/comments/1/edit", "/comments/1/delete", "/comments/1/vote",
	} {
		expectResponse(t, raw(http.MethodPost, path, nil, session, guestCookie), http.StatusForbidden, "")
	}
	expectResponse(t, raw(http.MethodPost, "/logout", withCSRF(nil, token), session, guestCookie), http.StatusForbidden, "")
	account := raw(http.MethodGet, "/account", nil, session, guestCookie)
	expectResponse(t, account, http.StatusOK, "")
	authToken := csrfValue(t, account.Body.String())
	crossOrigin := rawWebRequest(handler, http.MethodPost, "/logout", withCSRF(nil, authToken), session, nil, true)
	expectResponse(t, crossOrigin, http.StatusForbidden, "")
	assertSecurityHeaders(t, crossOrigin)
	expectResponse(t, raw(http.MethodGet, "/account", nil, session, nil), http.StatusOK, "")

	rotation := raw(http.MethodPost, "/login", withCSRF(form, authToken), session, guestCookie)
	expectResponse(t, rotation, http.StatusSeeOther, "/")
	replacement := responseCookie(t, rotation)
	expectResponse(t, raw(http.MethodPost, "/logout", withCSRF(nil, authToken), replacement, guestCookie), http.StatusForbidden, "")
}

func TestWebInputAndResponsePolicy(t *testing.T) {
	pool := startDatabase(t)
	handler := testHandler(t, pool, false)
	page := rawWebRequest(handler, http.MethodGet, "/register", nil, nil, nil, false)
	guest := guestCSRFCookie(page.Result())
	token := csrfValue(t, page.Body.String())
	assertSecurityHeaders(t, page)
	if page.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("guest token page can be cached")
	}
	for name, form := range map[string]url.Values{
		"unknown":         {"_csrf": {token}, "extra": {"x"}},
		"duplicate":       {"_csrf": {token}, "username": {"one", "two"}},
		"duplicate token": {"_csrf": {token, token}},
	} {
		t.Run(name, func(t *testing.T) {
			expectResponse(t, rawWebRequest(handler, http.MethodPost, "/register", form, nil, guest, false), http.StatusBadRequest, "")
		})
	}
	noQueryToken := rawWebRequest(handler, http.MethodPost, "/login?_csrf="+url.QueryEscape(token), url.Values{}, nil, guest, false)
	expectResponse(t, noQueryToken, http.StatusForbidden, "")

	for name, tc := range map[string]struct {
		contentType string
		body        string
		want        int
	}{
		"unsupported": {"application/json", "{}", http.StatusUnsupportedMediaType},
		"malformed":   {"application/x-www-form-urlencoded", "username=%ZZ", http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(tc.body))
			r.Header.Set("Content-Type", tc.contentType)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			expectResponse(t, w, tc.want, "")
			assertSecurityHeaders(t, w)
		})
	}

	send := testBrowser(t, pool)
	for _, path := range []string{"/?page=1&page=2", "/?sort=new&sort=top", "/?page=%ZZ", "/?page="} {
		expectResponse(t, send(http.MethodGet, path, nil, nil, false), http.StatusBadRequest, "")
	}
	for _, path := range []string{"/r/INVALID", "/u/INVALID", "/posts/+1", "/posts/0"} {
		expectResponse(t, send(http.MethodGet, path, nil, nil, false), http.StatusNotFound, "")
	}
	expectResponse(t, send(http.MethodGet, "/?campaign=%ZZ&sort=new", nil, nil, false), http.StatusOK, "")

	user := signInUser(t, send, "web_security")
	payload := `<em title="sample">plain text</em>`
	community := url.Values{"slug": {"example"}, "description": {payload}}
	expectResponse(t, send(http.MethodPost, "/communities", community, user, false), http.StatusSeeOther, "/r/example")
	directory := send(http.MethodGet, "/communities", nil, nil, false)
	assertEscaped(t, directory.Body.String(), payload)
	invalid := url.Values{"slug": {payload}, "description": {payload}}
	rerender := send(http.MethodPost, "/communities", invalid, user, false)
	expectResponse(t, rerender, http.StatusUnprocessableEntity, "")
	assertEscaped(t, rerender.Body.String(), payload)

	post := send(http.MethodPost, "/r/example/posts", url.Values{"title": {payload}, "body": {payload}}, user, false)
	path := post.Header().Get("Location")
	if post.Code != http.StatusSeeOther || !strings.HasPrefix(path, "/posts/") {
		t.Fatalf("could not create fixture post: %d", post.Code)
	}
	assertEscaped(t, send(http.MethodGet, path, nil, nil, false).Body.String(), payload)

	hx := http.Header{"HX-Request": {"true"}}
	fragment := send(http.MethodPost, path+"/vote", url.Values{"value": {"1"}}, user, false, hx)
	expectResponse(t, fragment, http.StatusOK, "")
	assertSecurityHeaders(t, fragment)
	if !strings.Contains(fragment.Body.String(), `hx-post="`+path+`/vote"`) ||
		fragment.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("fragment lacks an origin-relative action or cache protection")
	}
	csrfValue(t, fragment.Body.String())
}

func assertEscaped(t *testing.T, html, sample string) {
	t.Helper()
	if strings.Contains(html, sample) || !strings.Contains(html, "&lt;em") || !strings.Contains(html, "plain text") {
		t.Fatal("expected the sample markup to remain escaped text")
	}
}

func assertSecurityHeaders(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()
	headers := response.Header()
	if headers.Get("X-Content-Type-Options") != "nosniff" || headers.Get("X-Frame-Options") != "DENY" ||
		headers.Get("Referrer-Policy") != "strict-origin-when-cross-origin" ||
		headers.Get("Permissions-Policy") != "camera=(), microphone=(), geolocation=()" {
		t.Fatal("common security headers are missing or incorrect")
	}
	policy := headers.Get("Content-Security-Policy")
	if !strings.Contains(policy, "script-src 'self'") || !strings.Contains(policy, "frame-ancestors 'none'") ||
		strings.Contains(policy, "unsafe-inline") || strings.Contains(policy, "unsafe-eval") {
		t.Fatalf("unexpected enforced CSP: %q", policy)
	}
}
