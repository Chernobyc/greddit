//go:build integration

package integration

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSubscriptions(t *testing.T) {
	send := testBrowser(t, startDatabase(t))
	htmx := http.Header{"HX-Request": {"true"}}

	author, reader := signInUser(t, send, "writer"), signInUser(t, send, "reader")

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
	publish("golang", "Using Go contexts")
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
	expectResponse(t, send(http.MethodGet, "/static/htmx.min.js", nil, nil, false), http.StatusOK, "")
}

func expectFragment(t *testing.T, res *httptest.ResponseRecorder, action string) {
	t.Helper()
	expectResponse(t, res, http.StatusOK, "")
	html := res.Body.String()
	if strings.Contains(html, "<!doctype") || !strings.Contains(html, `hx-post="`+action+`"`) {
		t.Fatalf("expected a fragment with action %q, got %s", action, html)
	}
}
