//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestCommunities(t *testing.T) {
	pool := startDatabase(t)
	send := testBrowser(t, pool)

	author := signInUser(t, send, "writer")
	reader := signInUser(t, send, "reader")

	community := url.Values{"slug": {"golang"}, "description": {"Go discussions"}}
	expectResponse(t, send(http.MethodGet, "/communities/new", nil, nil, false), http.StatusSeeOther, "/login")
	expectResponse(t, send(http.MethodPost, "/communities", community, author, false), http.StatusSeeOther, "/r/golang")
	expectResponse(t, send(http.MethodPost, "/communities", community, reader, false), http.StatusUnprocessableEntity, "")
	invalidCommunity := url.Values{"slug": {"Go Lang"}}
	expectResponse(t, send(http.MethodPost, "/communities", invalidCommunity, reader, false), http.StatusUnprocessableEntity, "")
	directory := send(http.MethodGet, "/communities", nil, nil, false)
	expectResponse(t, directory, http.StatusOK, "")
	if !strings.Contains(directory.Body.String(), "Go discussions") {
		t.Fatal("community missing from the directory")
	}
	expectResponse(t, send(http.MethodGet, "/r/golang", nil, nil, false), http.StatusOK, "")
}
