//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestDiscussionsAndProfiles(t *testing.T) {
	pool := startDatabase(t)
	send := testBrowser(t, pool)
	htmx := http.Header{"HX-Request": {"true"}}
	writer, reader := signInUser(t, send, "writer"), signInUser(t, send, "reader")
	createCommunity := send(http.MethodPost, "/communities", url.Values{"slug": {"golang"}}, writer, false)
	expectResponse(t, createCommunity, http.StatusSeeOther, "/r/golang")

	publish := func(title string, cookie *http.Cookie) string {
		t.Helper()
		form := url.Values{"title": {title}, "body": {"Post body"}}
		res := send(http.MethodPost, "/r/golang/posts", form, cookie, false)
		location := res.Header().Get("Location")
		expectResponse(t, res, http.StatusSeeOther, location)
		if !strings.HasPrefix(location, "/posts/") {
			t.Fatalf("unexpected post URL %q", location)
		}
		return location
	}
	post := publish("Writer's post", writer)
	otherPost := publish("Reader's post", reader)

	createComment := func(body, parent string, cookie *http.Cookie) string {
		t.Helper()
		form := url.Values{"body": {body}}
		if parent != "" {
			form.Set("parent_id", parent)
		}
		res := send(http.MethodPost, post+"/comments", form, cookie, false)
		location := res.Header().Get("Location")
		expectResponse(t, res, http.StatusSeeOther, location)
		id, found := strings.CutPrefix(location, post+"#comment-")
		if !found || id == "" {
			t.Fatalf("unexpected comment link %q", location)
		}
		return id
	}

	root := createComment("Root <b>literal</b> text", "", writer)
	reply := createComment("Reader's reply", root, reader)
	rootURL, replyURL := "/comments/"+root, "/comments/"+reply

	expectResponse(t, send(http.MethodPost, post+"/comments", url.Values{"body": {"Guest comment"}}, nil, false), http.StatusSeeOther, "/login")
	expectResponse(t, send(http.MethodPost, post+"/comments", url.Values{"body": {"   "}}, reader, false), http.StatusUnprocessableEntity, "")
	foreignParent := url.Values{"body": {"Wrong post"}, "parent_id": {root}}
	expectResponse(t, send(http.MethodPost, otherPost+"/comments", foreignParent, reader, false), http.StatusUnprocessableEntity, "")
	thirdLevel := url.Values{"body": {"Too deeply nested"}, "parent_id": {reply}}
	expectResponse(t, send(http.MethodPost, post+"/comments", thirdLevel, reader, false), http.StatusUnprocessableEntity, "")

	discussion := send(http.MethodGet, post, nil, nil, false)
	expectResponse(t, discussion, http.StatusOK, "")
	html := discussion.Body.String()
	if !strings.Contains(html, "Root &lt;b&gt;literal&lt;/b&gt; text") ||
		!strings.Contains(html, "Reader&#39;s reply") || !strings.Contains(html, `href="/u/reader"`) ||
		!strings.Contains(html, `id="comment-`+reply+`"`) {
		t.Fatal("discussion did not show the root, reply, and author link")
	}
	feed := send(http.MethodGet, "/", nil, nil, false)
	expectResponse(t, feed, http.StatusOK, "")
	if !strings.Contains(feed.Body.String(), "Comments: 2") {
		t.Fatal("feed did not show the total number of comments")
	}
	profile := send(http.MethodGet, "/u/writer", nil, nil, false)
	expectResponse(t, profile, http.StatusOK, "")
	profileHTML := profile.Body.String()
	if !strings.Contains(profileHTML, "u/writer") || !strings.Contains(profileHTML, "Writer&#39;s post") ||
		strings.Contains(profileHTML, "Reader&#39;s post") {
		t.Fatal("public profile did not filter posts by author")
	}
	expectResponse(t, send(http.MethodGet, "/u/missing", nil, nil, false), http.StatusNotFound, "")

	edited := url.Values{"body": {"Updated root comment"}}
	expectResponse(t, send(http.MethodGet, rootURL+"/edit", nil, writer, false), http.StatusOK, "")
	expectResponse(t, send(http.MethodGet, rootURL+"/edit", nil, reader, false), http.StatusForbidden, "")
	expectResponse(t, send(http.MethodPost, rootURL+"/edit", edited, reader, false), http.StatusForbidden, "")
	expectResponse(t, send(http.MethodPost, rootURL+"/delete", nil, reader, false), http.StatusForbidden, "")
	expectResponse(t, send(http.MethodPost, rootURL+"/edit", edited, writer, false), http.StatusSeeOther, post+"#comment-"+root)

	updatedDiscussion := send(http.MethodGet, post, nil, nil, false)
	expectResponse(t, updatedDiscussion, http.StatusOK, "")
	if !strings.Contains(updatedDiscussion.Body.String(), edited.Get("body")) {
		t.Fatal("edited text was missing from the discussion")
	}

	expectResponse(t, send(http.MethodPost, rootURL+"/vote", url.Values{"value": {"1"}}, reader, false), http.StatusSeeOther, post+"#comment-"+root)
	for _, tc := range []struct{ value, score string }{{"1", "1"}, {"-1", "-1"}, {"0", "0"}, {"1", "1"}} {
		res := send(http.MethodPost, rootURL+"/vote", url.Values{"value": {tc.value}}, reader, false, htmx)
		expectFragment(t, res, rootURL+"/vote")
		if !strings.Contains(res.Body.String(), `aria-label="Score">`+tc.score+"</output>") {
			t.Fatalf("unexpected score after vote %s", tc.value)
		}
	}
	expectResponse(t, send(http.MethodPost, rootURL+"/delete", nil, writer, false), http.StatusSeeOther, post+"#comments")
	var promoted bool
	if err := pool.admin.QueryRow(t.Context(), "SELECT parent_id IS NULL FROM comments WHERE id = $1::text::bigint", reply).Scan(&promoted); err != nil || !promoted {
		t.Fatalf("reply was not promoted after deleting its parent: %v", err)
	}
	discussion = send(http.MethodGet, post, nil, nil, false)
	expectResponse(t, discussion, http.StatusOK, "")
	if !strings.Contains(discussion.Body.String(), "Reader&#39;s reply") ||
		strings.Contains(discussion.Body.String(), "Updated root comment") {
		t.Fatal("discussion did not preserve the reply and remove the parent")
	}
	expectResponse(t, send(http.MethodPost, rootURL+"/vote", url.Values{"value": {"1"}}, reader, false), http.StatusNotFound, "")

	createComment("Reply after promotion", reply, writer)
	expectResponse(t, send(http.MethodPost, replyURL+"/vote", url.Values{"value": {"1"}}, writer, false), http.StatusSeeOther, post+"#comment-"+reply)
	expectResponse(t, send(http.MethodPost, post+"/delete", nil, writer, false), http.StatusSeeOther, "/r/golang")
	var remainingComments, remainingVotes int64
	if err := pool.admin.QueryRow(t.Context(), "SELECT (SELECT count(*) FROM comments), (SELECT count(*) FROM comment_votes)").Scan(&remainingComments, &remainingVotes); err != nil {
		t.Fatal(err)
	}
	if remainingComments != 0 || remainingVotes != 0 {
		t.Fatalf("post deletion left %d comments and %d comment votes", remainingComments, remainingVotes)
	}
}
