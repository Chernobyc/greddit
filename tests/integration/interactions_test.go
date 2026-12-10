//go:build integration

package integration

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSubscriptionsAndPostVotes(t *testing.T) {
	send := testBrowser(t, startDatabase(t))
	htmx := http.Header{"HX-Request": {"true"}}

	signIn := func(username string) *http.Cookie {
		t.Helper()
		form := url.Values{"username": {username}, "password": {"test password"}}
		expectResponse(t, send(http.MethodPost, "/register", form, nil, false), http.StatusSeeOther, "/login")
		response := send(http.MethodPost, "/login", form, nil, false)
		expectResponse(t, response, http.StatusSeeOther, "/")
		return responseCookie(t, response)
	}
	author, reader := signIn("writer"), signIn("reader")

	publish := func(slug string, title string) string {
		t.Helper()
		expectResponse(t, send(http.MethodPost, "/communities", url.Values{"slug": {slug}}, author, false), http.StatusSeeOther, "/r/"+slug)
		form := url.Values{"title": {title}, "body": {"Post body"}}
		res := send(http.MethodPost, "/r/"+slug+"/posts", form, author, false)
		location := res.Header().Get("Location")
		expectResponse(t, res, http.StatusSeeOther, location)
		if !strings.HasPrefix(location, "/posts/") {
			t.Fatalf("unexpected post URL %q", location)
		}
		return location
	}
	goPost := publish("golang", "Using Go contexts")
	publish("python", "Using Python generators")

	expectResponse(t, send(http.MethodGet, "/subscriptions", nil, nil, false), http.StatusSeeOther, "/login")
	empty := send(http.MethodGet, "/subscriptions", nil, reader, false)
	expectResponse(t, empty, http.StatusOK, "")
	if strings.Contains(empty.Body.String(), "Using Go contexts") {
		t.Fatal("an unsubscribed community appeared in the subscriptions feed")
	}

	expectResponse(t, send(http.MethodPost, "/r/golang/subscribe", nil, reader, false), http.StatusSeeOther, "/r/golang")
	subscription := send(http.MethodPost, "/r/golang/subscribe", nil, reader, false, htmx)
	expectFragment(t, subscription, "/r/golang/unsubscribe")
	subscribedPage := send(http.MethodGet, "/r/golang", nil, reader, false)
	if !strings.Contains(subscribedPage.Body.String(), "/r/golang/unsubscribe") {
		t.Fatal("subscription button lost its state after navigation")
	}
	subscriptions := send(http.MethodGet, "/subscriptions", nil, reader, false)
	expectResponse(t, subscriptions, http.StatusOK, "")
	if !strings.Contains(subscriptions.Body.String(), "Using Go contexts") ||
		strings.Contains(subscriptions.Body.String(), "Using Python generators") {
		t.Fatal("the subscriptions feed did not filter by subscribed communities")
	}
	authorFeed := send(http.MethodGet, "/subscriptions", nil, author, false)
	expectResponse(t, authorFeed, http.StatusOK, "")
	if strings.Contains(authorFeed.Body.String(), "Using Go contexts") {
		t.Fatal("a subscription leaked between users")
	}
	expectFragment(t, send(http.MethodPost, "/r/golang/unsubscribe", nil, reader, false, htmx), "/r/golang/subscribe")
	expectResponse(t, send(http.MethodPost, "/r/golang/unsubscribe", nil, reader, false), http.StatusSeeOther, "/r/golang")
	empty = send(http.MethodGet, "/subscriptions", nil, reader, false)
	if strings.Contains(empty.Body.String(), "Using Go contexts") {
		t.Fatal("the community remained in the feed after unsubscribing")
	}

	votePath := goPost + "/vote"
	up := url.Values{"value": {"1"}}
	expired := send(http.MethodPost, votePath, up, nil, false, htmx)
	expectResponse(t, expired, http.StatusOK, "")
	if expired.Header().Get("HX-Redirect") != "/login" {
		t.Fatal("the HTMX request without a session did not redirect to login")
	}
	expectResponse(t, send(http.MethodPost, votePath, up, reader, true, htmx), http.StatusForbidden, "")
	expectResponse(t, send(http.MethodPost, votePath, up, author, false), http.StatusSeeOther, goPost)

	cases := []struct{ value, score, pressed string }{
		{value: "1", score: "2", pressed: "true"},
		{value: "1", score: "2", pressed: "true"},
		{value: "-1", score: "0", pressed: "true"},
		{value: "0", score: "1", pressed: "false"},
		{value: "0", score: "1", pressed: "false"},
	}
	for _, tc := range cases {
		fragment := send(http.MethodPost, votePath, url.Values{"value": {tc.value}}, reader, false, htmx)
		expectFragment(t, fragment, votePath)
		html := fragment.Body.String()
		if !strings.Contains(html, `aria-label="Рейтинг">`+tc.score+"</output>") ||
			!strings.Contains(html, `aria-pressed="`+tc.pressed+`"`) ||
			(tc.pressed == "false" && strings.Contains(html, `aria-pressed="true"`)) {
			t.Fatalf("vote %s returned unexpected score or selected state: %s", tc.value, html)
		}
	}
	expectResponse(t, send(http.MethodPost, votePath, url.Values{"value": {"2"}}, reader, false), http.StatusUnprocessableEntity, "")
	expectResponse(t, send(http.MethodPost, "/posts/999999/vote", up, reader, false), http.StatusNotFound, "")
	expectResponse(t, send(http.MethodGet, "/static/htmx.min.js", nil, nil, false), http.StatusOK, "")

	for _, tc := range []struct{ path, first string }{
		{path: "/", first: "Using Python generators"},
		{path: "/?sort=top", first: "Using Go contexts"},
	} {
		res := send(http.MethodGet, tc.path, nil, nil, false)
		expectResponse(t, res, http.StatusOK, "")
		html := res.Body.String()
		goIndex, pythonIndex := strings.Index(html, "Using Go contexts"), strings.Index(html, "Using Python generators")
		if goIndex == -1 || pythonIndex == -1 || (goIndex < pythonIndex) != (tc.first == "Using Go contexts") {
			t.Fatalf("unexpected order in %s", tc.path)
		}
	}
}

func expectFragment(t *testing.T, res *httptest.ResponseRecorder, action string) {
	t.Helper()
	expectResponse(t, res, http.StatusOK, "")
	html := res.Body.String()
	if strings.Contains(html, "<!doctype") || !strings.Contains(html, `hx-post="`+action+`"`) {
		t.Fatalf("expected a fragment with action %q, got %s", action, html)
	}
}
