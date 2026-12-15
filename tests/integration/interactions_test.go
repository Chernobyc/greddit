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

	expectResponse(t, send(http.MethodPost, "/communities", url.Values{"slug": {"golang"}}, author, false), http.StatusSeeOther, "/r/golang")
	expectResponse(t, send(http.MethodPost, "/r/golang/subscribe", nil, reader, false), http.StatusSeeOther, "/r/golang")
	subscription := send(http.MethodPost, "/r/golang/subscribe", nil, reader, false, htmx)
	expectFragment(t, subscription, "/r/golang/unsubscribe")
	subscribedPage := send(http.MethodGet, "/r/golang", nil, reader, false)
	if !strings.Contains(subscribedPage.Body.String(), "/r/golang/unsubscribe") {
		t.Fatal("subscription button lost its state after navigation")
	}
	expectFragment(t, send(http.MethodPost, "/r/golang/unsubscribe", nil, reader, false, htmx), "/r/golang/subscribe")
	expectResponse(t, send(http.MethodPost, "/r/golang/unsubscribe", nil, reader, false), http.StatusSeeOther, "/r/golang")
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
