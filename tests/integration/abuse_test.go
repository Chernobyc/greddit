//go:build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chernobyc/greddit/internal/database"
)

func TestAuthRateLimits(t *testing.T) {
	pool := startDatabase(t)
	var logs bytes.Buffer
	send := browserFor(t, testHandlerWithLogs(t, pool, false, &logs))
	signInUser(t, send, "existing")
	for _, username := range []string{"existing", "unknown"} {
		form := url.Values{"username": {username}, "password": {"invalid password phrase"}}
		for range 5 {
			response := send(http.MethodPost, "/login", form, nil, false)
			expectResponse(t, response, http.StatusUnprocessableEntity, "")
			expectEvent(t, logs.String(), response, "login", "denied")
		}
		limited := send(http.MethodPost, "/login", form, nil, false)
		expectRetry(t, limited, "900")
		expectEvent(t, logs.String(), limited, "rate_limit", "denied")
		recoverForm := url.Values{"username": {username}, "code": {"invalid"}, "new_password": {"different password phrase"}}
		for range 5 {
			expectResponse(t, send(http.MethodPost, "/recover", recoverForm, nil, false), http.StatusUnprocessableEntity, "")
		}
		expectRetry(t, send(http.MethodPost, "/recover", recoverForm, nil, false), "900")
	}
	for i := range 17 { // Sign-in above consumed 13 requests from this IP.
		form := url.Values{"username": {fmt.Sprintf("guest_%d", i)}, "password": {"invalid password phrase"}}
		expectResponse(t, send(http.MethodPost, "/login", form, nil, false), http.StatusUnprocessableEntity, "")
	}
	expectRetry(t, send(http.MethodPost, "/login", url.Values{"username": {"remaining_guest"}}, nil, false), "900")
	for i := range 4 { // The existing fixture consumed one registration.
		form := url.Values{"username": {fmt.Sprintf("registration_%d", i)}, "password": {"registration password phrase"}}
		expectResponse(t, send(http.MethodPost, "/register", form, nil, false), http.StatusOK, "")
	}
	expectRetry(t, send(http.MethodPost, "/register", url.Values{}, nil, false), "900")
}

func TestSignedInRateLimits(t *testing.T) {
	pool := startDatabase(t)
	send := testBrowser(t, pool)
	user := signInUser(t, send, "contributor")
	other := signInUser(t, send, "other_user")
	login := send(http.MethodPost, "/login", url.Values{
		"username": {"contributor"}, "password": {"test password phrase"},
	}, nil, false)
	secondSession := responseCookie(t, login)
	for i := range 5 {
		slug := fmt.Sprintf("topic_%d", i)
		expectResponse(t, send(http.MethodPost, "/communities", url.Values{"slug": {slug}}, user, false), http.StatusSeeOther, "/r/"+slug)
	}
	expectRetry(t, send(http.MethodPost, "/communities", url.Values{"slug": {"excess"}}, secondSession, false), "3600")
	body := url.Values{"title": {"Post title"}, "body": {"Post text"}}
	creation := send(http.MethodPost, "/r/topic_0/posts", body, user, false)
	post := creation.Header().Get("Location")
	if creation.Code != http.StatusSeeOther || !strings.HasPrefix(post, "/posts/") {
		t.Fatalf("post creation returned %d with location %q", creation.Code, post)
	}
	for range 9 {
		expectResponse(t, send(http.MethodPost, post+"/edit", body, secondSession, false), http.StatusSeeOther, post)
	}
	rename := url.Values{"current_password": {"test password phrase"}, "username": {"renamed_user"}}
	expectResponse(t, send(http.MethodPost, "/account/username", rename, user, false), http.StatusSeeOther, "/account")
	expectRetry(t, send(http.MethodPost, post+"/edit", body, user, false), "900")
	var commentPath string
	for range 30 {
		comment := send(http.MethodPost, post+"/comments", url.Values{"body": {"Comment text"}}, user, false)
		_, id, ok := strings.Cut(comment.Header().Get("Location"), "#comment-")
		if comment.Code != http.StatusSeeOther || !ok {
			t.Fatalf("comment creation returned %d without a comment anchor", comment.Code)
		}
		commentPath = "/comments/" + id
	}
	expectRetry(t, send(http.MethodPost, commentPath+"/edit", url.Values{"body": {"Edited text"}}, user, false), "900")
	expectResponse(t, send(http.MethodPost, commentPath+"/delete", nil, user, false), http.StatusSeeOther, post+"#comments")

	for range 59 {
		expectResponse(t, send(http.MethodPost, post+"/vote", url.Values{"value": {"1"}}, user, false, http.Header{"HX-Request": {"true"}}), http.StatusOK, "")
	}
	expectResponse(t, send(http.MethodPost, "/r/topic_0/subscribe", nil, user, false), http.StatusSeeOther, "/r/topic_0")
	expectRetry(t, send(http.MethodPost, "/r/topic_0/unsubscribe", nil, user, false), "60")
	expectResponse(t, send(http.MethodPost, "/r/topic_0/subscribe", nil, other, false), http.StatusSeeOther, "/r/topic_0")
	expectResponse(t, send(http.MethodPost, post+"/delete", nil, user, false), http.StatusSeeOther, "/r/topic_0")
}

func TestFormSpecificBodyLimit(t *testing.T) {
	send := testBrowser(t, startDatabase(t))
	form := url.Values{"username": {"example"}, "password": {strings.Repeat("a", 16*1024)}}
	expectResponse(t, send(http.MethodPost, "/register", form, nil, false), http.StatusRequestEntityTooLarge, "")
}

func TestDBBudgetIncludesPoolAcquisition(t *testing.T) {
	base := startDatabase(t)
	cfg := base.Config()
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	conn, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()

	parent, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	var result int
	err = database.WithTimeout(pool).QueryRow(parent, "SELECT 1").Scan(&result)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("pool acquisition returned %v, want deadline exceeded", err)
	}
}

func expectRetry(t *testing.T, response *httptest.ResponseRecorder, delay string) {
	t.Helper()
	expectResponse(t, response, http.StatusTooManyRequests, "")
	if response.Header().Get("Retry-After") != delay || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected retry metadata: %q, %q", response.Header().Get("Retry-After"), response.Header().Get("Cache-Control"))
	}
}
