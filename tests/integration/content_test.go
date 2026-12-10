//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestCommunitiesAndPosts(t *testing.T) {
	pool := startDatabase(t)
	send := testBrowser(t, pool)

	signIn := func(username string) *http.Cookie {
		t.Helper()
		form := url.Values{"username": {username}, "password": {"test password"}}
		expectResponse(t, send(http.MethodPost, "/register", form, nil, false), http.StatusSeeOther, "/login")
		response := send(http.MethodPost, "/login", form, nil, false)
		expectResponse(t, response, http.StatusSeeOther, "/")
		return responseCookie(t, response)
	}
	author := signIn("writer")
	reader := signIn("reader")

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

	expectResponse(t, send(http.MethodGet, "/r/golang/posts/new", nil, author, false), http.StatusOK, "")
	original := url.Values{"title": {"How do contexts work?"}, "body": {"Example <b>literal markup</b>."}}
	expectResponse(t, send(http.MethodPost, "/r/golang/posts", original, nil, false), http.StatusSeeOther, "/login")
	response := send(http.MethodPost, "/r/golang/posts", original, author, false)
	location := response.Header().Get("Location")
	if !strings.HasPrefix(location, "/posts/") {
		t.Fatalf("expected a post URL, got %q with status %d", location, response.Code)
	}
	expectResponse(t, response, http.StatusSeeOther, location)
	expectResponse(t, send(http.MethodPost, "/r/golang/posts", url.Values{"title": {"  "}, "body": {"text"}}, author, false), http.StatusUnprocessableEntity, "")
	expectResponse(t, send(http.MethodPost, "/r/missing/posts", original, author, false), http.StatusNotFound, "")

	for _, path := range []string{"/", "/r/golang"} {
		feed := send(http.MethodGet, path, nil, nil, false)
		expectResponse(t, feed, http.StatusOK, "")
		if !strings.Contains(feed.Body.String(), original.Get("title")) {
			t.Fatalf("post missing from %s", path)
		}
	}
	publicPost := send(http.MethodGet, location, nil, nil, false)
	expectResponse(t, publicPost, http.StatusOK, "")
	if !strings.Contains(publicPost.Body.String(), "&lt;b&gt;literal markup&lt;/b&gt;") {
		t.Fatal("post body was not rendered as plain text")
	}
	css := send(http.MethodGet, "/static/bootstrap.min.css", nil, nil, false)
	expectResponse(t, css, http.StatusOK, "")
	if !strings.HasPrefix(css.Header().Get("Content-Type"), "text/css") {
		t.Fatal("Bootstrap stylesheet did not have a CSS content type")
	}

	updated := url.Values{"title": {"Working with contexts"}, "body": {"Updated body"}}
	expectResponse(t, send(http.MethodGet, location+"/edit", nil, author, false), http.StatusOK, "")
	expectResponse(t, send(http.MethodGet, location+"/edit", nil, reader, false), http.StatusForbidden, "")
	expectResponse(t, send(http.MethodPost, location+"/edit", updated, reader, false), http.StatusForbidden, "")
	expectResponse(t, send(http.MethodPost, location+"/delete", nil, reader, false), http.StatusForbidden, "")
	expectResponse(t, send(http.MethodPost, location+"/edit", updated, author, false), http.StatusSeeOther, location)
	edited := send(http.MethodGet, location, nil, reader, false)
	expectResponse(t, edited, http.StatusOK, "")
	if !strings.Contains(edited.Body.String(), updated.Get("body")) {
		t.Fatal("edited body missing from the post")
	}

	expectResponse(t, send(http.MethodPost, "/communities", url.Values{"slug": {"python"}}, reader, false), http.StatusSeeOther, "/r/python")
	for i := 1; i <= 20; i++ {
		title := fmt.Sprintf("Newer publication %02d", i)
		form := url.Values{"title": {title}, "body": {"Pagination fixture"}}
		created := send(http.MethodPost, "/r/python/posts", form, reader, false)
		expectResponse(t, created, http.StatusSeeOther, created.Header().Get("Location"))
	}
	firstPage := send(http.MethodGet, "/", nil, nil, false)
	expectResponse(t, firstPage, http.StatusOK, "")
	firstHTML := firstPage.Body.String()
	if strings.Contains(firstHTML, updated.Get("title")) ||
		!strings.Contains(firstHTML, "/?page=2") || strings.Count(firstHTML, "Newer publication") != 20 {
		t.Fatal("first page did not contain exactly the 20 newest posts")
	}
	if strings.Index(firstHTML, "Newer publication 20") > strings.Index(firstHTML, "Newer publication 01") {
		t.Fatal("first page was not ordered from newest to oldest")
	}
	secondPage := send(http.MethodGet, "/?page=2", nil, nil, false)
	expectResponse(t, secondPage, http.StatusOK, "")
	if !strings.Contains(secondPage.Body.String(), updated.Get("title")) {
		t.Fatal("the older post was missing from page two")
	}
	communityFeed := send(http.MethodGet, "/r/golang", nil, nil, false)
	expectResponse(t, communityFeed, http.StatusOK, "")
	if !strings.Contains(communityFeed.Body.String(), updated.Get("title")) ||
		strings.Contains(communityFeed.Body.String(), "Newer publication") {
		t.Fatal("community feed included posts from another community")
	}
	expectResponse(t, send(http.MethodGet, "/?page=-1", nil, nil, false), http.StatusBadRequest, "")
	expectResponse(t, send(http.MethodGet, location+"/delete", nil, author, false), http.StatusOK, "")
	expectResponse(t, send(http.MethodPost, location+"/delete", nil, author, false), http.StatusSeeOther, "/r/golang")
	expectResponse(t, send(http.MethodGet, location, nil, nil, false), http.StatusNotFound, "")
}
