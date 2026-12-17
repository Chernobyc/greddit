package posts

import (
	"errors"
	"net/http"

	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/Chernobyc/greddit/internal/comments"
	"github.com/Chernobyc/greddit/internal/communities"
	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/Chernobyc/greddit/internal/securitylog"
	"github.com/Chernobyc/greddit/internal/users"
	"github.com/Chernobyc/greddit/internal/webhttp"
	"github.com/Chernobyc/greddit/web/views/pages"
)

type handler struct {
	posts       *Service
	communities *communities.Service
	comments    *comments.Service
}

// RegisterRoutes adds the public feeds, post pages, profiles, and author-only forms to Echo.
func RegisterRoutes(e *echo.Echo, service *Service, communityService *communities.Service, commentService *comments.Service, writeLimit, interactionsLimit echo.MiddlewareFunc) {
	h := handler{posts: service, communities: communityService, comments: commentService}
	formLimit := middleware.BodyLimit(128 * 1024)

	e.GET("/", h.feed)
	e.GET("/subscriptions", h.feed, auth.RequireUser)
	e.GET("/u/:username", h.feed)
	e.GET("/r/:slug", h.feed)
	e.GET("/r/:slug/posts/new", h.newPost, auth.RequireUser)
	e.POST("/r/:slug/posts", h.createPost, auth.RequireUser, writeLimit, formLimit, webhttp.Form("title", "body"))
	e.GET("/posts/:id", h.showPost)
	e.POST("/posts/:id/vote", h.vote, auth.RequireUser, interactionsLimit, middleware.BodyLimit(1024), webhttp.Form("value"))
	e.GET("/posts/:id/edit", h.editPost, auth.RequireUser)
	e.POST("/posts/:id/edit", h.updatePost, auth.RequireUser, writeLimit, formLimit, webhttp.Form("title", "body"))
	e.GET("/posts/:id/delete", h.confirmDelete, auth.RequireUser)
	e.POST("/posts/:id/delete", h.deletePost, auth.RequireUser, middleware.BodyLimit(1024), webhttp.Form())
}

func (h *handler) feed(c *echo.Context) error {
	ctx := c.Request().Context()
	user := auth.CurrentUser(c)
	filter := FeedFilter{ViewerID: user.ID, Page: 1}
	data := pages.FeedPage{
		Username: user.Username,
		Heading:  "Posts",
		Path:     "/",
	}
	if c.Request().URL.Path == "/subscriptions" {
		filter.SubscriptionsOnly = true
		data.Heading, data.Path = "Subscription feed", "/subscriptions"
	}
	query, err := webhttp.QueryFields(c.Request().URL.RawQuery, "page", "sort")
	if err != nil {
		return echo.ErrBadRequest
	}
	switch query.Get("sort") {
	case "", "new":
		data.Sort = "new"
	case "top":
		data.Sort = "top"
		filter.SortByScore = true
	default:
		return echo.ErrBadRequest
	}
	if query.Has("page") {
		input := query.Get("page")
		page, valid := webhttp.PositiveID(input, 32)
		if !valid {
			return echo.ErrBadRequest
		}
		filter.Page = page
	}

	if slug := c.Param("slug"); slug != "" {
		if !communities.ValidSlug(slug) {
			return echo.ErrNotFound
		}
		community, err := h.communities.Get(ctx, slug)
		if err != nil {
			return httpError(c, err)
		}
		filter.CommunityID = community.ID
		data.Heading = "r/" + community.Slug
		data.Path = "/r/" + community.Slug
		data.Community = &pages.CommunityPage{
			Slug: community.Slug, Description: community.Description, Creator: community.Creator,
		}
		if user.ID != 0 {
			data.Community.Subscribed, err = h.communities.IsSubscribed(ctx, user.ID, community.ID)
			if err != nil {
				return err
			}
		}
	}

	if username := c.Param("username"); username != "" {
		if !users.ValidUsername(username) {
			return echo.ErrNotFound
		}
		author, err := h.posts.GetAuthor(ctx, username)
		if errors.Is(err, errAuthorDeleted) {
			return webhttp.Render(c, http.StatusNotFound, pages.DeletedProfile(user.Username))
		}
		if err != nil {
			return httpError(c, err)
		}
		filter.AuthorID = author.ID
		data.Heading, data.Path = "u/"+author.Username, "/u/"+author.Username
	}

	rows, hasNext, err := h.posts.List(ctx, filter)
	if err != nil {
		return err
	}
	for _, row := range rows {
		data.Posts = append(data.Posts, pages.PostSummary{
			ID: row.ID, Title: row.Title, Author: row.Author, Community: row.CommunitySlug,
			PublishedAt: row.CreatedAt.Time, Score: row.Score, ViewerVote: row.ViewerVote, CommentCount: row.CommentCount,
		})
	}
	data.Page = filter.Page
	data.HasNext = hasNext
	return webhttp.Render(c, http.StatusOK, pages.Feed(data))
}

func (h *handler) newPost(c *echo.Context) error {
	slug := c.Param("slug")
	if !communities.ValidSlug(slug) {
		return echo.ErrNotFound
	}
	community, err := h.communities.Get(c.Request().Context(), slug)
	if err != nil {
		return httpError(c, err)
	}
	return webhttp.Render(c, http.StatusOK, pages.PostEditor(auth.CurrentUser(c).Username, pages.PostForm{
		Community: community.Slug,
	}))
}

func (h *handler) createPost(c *echo.Context) error {
	ctx := c.Request().Context()
	slug := c.Param("slug")
	if !communities.ValidSlug(slug) {
		return echo.ErrNotFound
	}
	community, err := h.communities.Get(ctx, slug)
	if err != nil {
		return httpError(c, err)
	}
	form := pages.PostForm{Community: community.Slug}
	readPostForm(c, &form)
	user := auth.CurrentUser(c)
	id, err := h.posts.Create(ctx, form.Community, user.ID, form.Title, form.Body)
	if err != nil {
		return postFormError(c, user.Username, form, err)
	}
	return c.Redirect(http.StatusSeeOther, postPath(id))
}

func (h *handler) showPost(c *echo.Context) error {
	id, err := postID(c)
	if err != nil {
		return err
	}
	row, err := h.posts.Get(c.Request().Context(), id)
	if err != nil {
		return httpError(c, err)
	}
	user := auth.CurrentUser(c)
	vote, err := h.posts.GetVote(c.Request().Context(), id, user.ID)
	if err != nil {
		return httpError(c, err)
	}
	threads, err := h.comments.List(c.Request().Context(), id, user.ID)
	if err != nil {
		return err
	}
	discussion := make([]pages.CommentThread, 0, len(threads))
	for _, thread := range threads {
		item := pages.CommentThread{Root: commentView(thread.Root, user.ID)}
		for _, reply := range thread.Replies {
			item.Replies = append(item.Replies, commentView(reply, user.ID))
		}
		discussion = append(discussion, item)
	}
	return webhttp.Render(c, http.StatusOK, pages.SinglePost(user.Username, pages.PostPage{
		PostSummary: pages.PostSummary{
			ID: row.Post.ID, Title: row.Post.Title, Community: row.CommunitySlug, Author: row.Author,
			PublishedAt: row.Post.CreatedAt.Time, Score: vote.Score, ViewerVote: vote.ViewerVote,
		},
		Body: row.Post.Body, CanEdit: row.Post.AuthorID.Int64 == user.ID && user.Username != "", Threads: discussion,
	}))
}

func commentView(row sqlc.ListCommentsRow, viewerID int64) pages.CommentView {
	return pages.CommentView{
		ID: row.ID, Author: row.Author, Body: row.Body, PublishedAt: row.CreatedAt.Time,
		Score: row.Score, ViewerVote: row.ViewerVote, CanEdit: viewerID != 0 && viewerID == row.AuthorID.Int64,
	}
}

func (h *handler) editPost(c *echo.Context) error {
	form, err := h.editablePost(c)
	if err != nil {
		return err
	}
	return webhttp.Render(c, http.StatusOK, pages.PostEditor(auth.CurrentUser(c).Username, form))
}

func (h *handler) updatePost(c *echo.Context) error {
	form, err := h.editablePost(c)
	if err != nil {
		return err
	}
	readPostForm(c, &form)
	user := auth.CurrentUser(c)
	if err := h.posts.Update(c.Request().Context(), form.ID, user.ID, form.Title, form.Body); err != nil {
		return postFormError(c, user.Username, form, err)
	}
	return c.Redirect(http.StatusSeeOther, postPath(form.ID))
}

func (h *handler) confirmDelete(c *echo.Context) error {
	form, err := h.editablePost(c)
	if err != nil {
		return err
	}
	return webhttp.Render(c, http.StatusOK, pages.ConfirmPostDeletion(auth.CurrentUser(c).Username, form))
}

func (h *handler) deletePost(c *echo.Context) error {
	form, err := h.editablePost(c)
	if err != nil {
		return err
	}
	if err := h.posts.Delete(c.Request().Context(), form.ID, auth.CurrentUser(c).ID); err != nil {
		return httpError(c, err)
	}
	return c.Redirect(http.StatusSeeOther, "/r/"+form.Community)
}

func (h *handler) editablePost(c *echo.Context) (pages.PostForm, error) {
	id, err := postID(c)
	if err != nil {
		return pages.PostForm{}, err
	}
	row, err := h.posts.GetForAuthor(c.Request().Context(), id, auth.CurrentUser(c).ID)
	if err != nil {
		return pages.PostForm{}, httpError(c, err)
	}
	return pages.PostForm{ID: id, Community: row.CommunitySlug, Title: row.Post.Title, Body: row.Post.Body}, nil
}

func readPostForm(c *echo.Context, form *pages.PostForm) {
	fields := c.Request().PostForm
	form.Title, form.Body = fields.Get("title"), fields.Get("body")
}

func postFormError(c *echo.Context, username string, form pages.PostForm, err error) error {
	switch {
	case errors.Is(err, errTitle):
		form.TitleError = "Enter a title between 1 and 200 characters."
	case errors.Is(err, errBody):
		form.BodyError = "Enter post text between 1 and 10,000 characters."
	default:
		return httpError(c, err)
	}
	return webhttp.Render(c, http.StatusUnprocessableEntity, pages.PostEditor(username, form))
}

func postID(c *echo.Context) (int64, error) {
	id, valid := webhttp.PositiveID(c.Param("id"), 64)
	if !valid {
		return 0, echo.ErrNotFound
	}
	return id, nil
}

func postPath(id int64) string {
	return "/posts/" + strconv.FormatInt(id, 10)
}

func httpError(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, errAuthorNotFound), errors.Is(err, errPostNotFound), errors.Is(err, errCommunityNotFound), errors.Is(err, communities.ErrNotFound):
		return echo.ErrNotFound
	case errors.Is(err, errNotAuthor):
		securitylog.Event(c, "authorization", "denied", "author_required", 0)
		return echo.ErrForbidden
	default:
		return err
	}
}
