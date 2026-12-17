package comments

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/Chernobyc/greddit/internal/securitylog"
	"github.com/Chernobyc/greddit/internal/webhttp"
	"github.com/Chernobyc/greddit/web/views/pages"
)

type handler struct {
	comments *Service
}

// RegisterRoutes adds the comment forms, author actions, and voting endpoint.
func RegisterRoutes(e *echo.Echo, service *Service, writeLimit, interactionsLimit echo.MiddlewareFunc) {
	h := handler{comments: service}
	formLimit := middleware.BodyLimit(40 * 1024)

	e.POST("/posts/:id/comments", h.create, auth.RequireUser, writeLimit, formLimit, webhttp.Form("body", "parent_id"))
	e.GET("/comments/:id/edit", h.edit, auth.RequireUser)
	e.POST("/comments/:id/edit", h.update, auth.RequireUser, writeLimit, formLimit, webhttp.Form("body"))
	e.POST("/comments/:id/delete", h.delete, auth.RequireUser, middleware.BodyLimit(1024), webhttp.Form())
	e.POST("/comments/:id/vote", h.vote, auth.RequireUser, interactionsLimit, middleware.BodyLimit(1024), webhttp.Form("value"))
}

func (h *handler) create(c *echo.Context) error {
	postID, err := routeID(c)
	if err != nil {
		return err
	}
	r := c.Request()
	form := pages.CommentForm{PostID: postID, Body: r.PostForm.Get("body")}
	if parent := r.PostForm.Get("parent_id"); parent != "" {
		id, valid := webhttp.PositiveID(parent, 64)
		if !valid {
			return echo.ErrBadRequest
		}
		form.ParentID = id
	}
	user := auth.CurrentUser(c)
	id, err := h.comments.Create(r.Context(), postID, form.ParentID, user.ID, form.Body)
	switch {
	case err == nil:
		return c.Redirect(http.StatusSeeOther, commentLocation(postID, id))
	case errors.Is(err, errInvalidParent):
		form.ParentID = 0
		form.Error = "This comment cannot be replied to. You can post your text as a new comment."
	case errors.Is(err, errBody):
		form.Error = bodyError
	default:
		return httpError(c, err)
	}
	return webhttp.Render(c, http.StatusUnprocessableEntity, pages.CommentEditor(user.Username, form))
}

func (h *handler) edit(c *echo.Context) error {
	id, err := routeID(c)
	if err != nil {
		return err
	}
	user := auth.CurrentUser(c)
	comment, err := h.comments.getForAuthor(c.Request().Context(), id, user.ID)
	if err != nil {
		return httpError(c, err)
	}
	return webhttp.Render(c, http.StatusOK, pages.CommentEditor(user.Username, pages.CommentForm{
		ID: id, PostID: comment.PostID, Body: comment.Body,
	}))
}

func (h *handler) update(c *echo.Context) error {
	id, err := routeID(c)
	if err != nil {
		return err
	}
	r := c.Request()
	user := auth.CurrentUser(c)
	body := r.PostForm.Get("body")
	postID, err := h.comments.Update(r.Context(), id, user.ID, body)
	if errors.Is(err, errBody) {
		comment, lookupErr := h.comments.getForAuthor(r.Context(), id, user.ID)
		if lookupErr != nil {
			return httpError(c, lookupErr)
		}
		return webhttp.Render(c, http.StatusUnprocessableEntity, pages.CommentEditor(user.Username, pages.CommentForm{
			ID: id, PostID: comment.PostID, Body: body, Error: bodyError,
		}))
	}
	if err != nil {
		return httpError(c, err)
	}
	return c.Redirect(http.StatusSeeOther, commentLocation(postID, id))
}

func (h *handler) delete(c *echo.Context) error {
	id, err := routeID(c)
	if err != nil {
		return err
	}
	postID, err := h.comments.Delete(c.Request().Context(), id, auth.CurrentUser(c).ID)
	if err != nil {
		return httpError(c, err)
	}
	return c.Redirect(http.StatusSeeOther, "/posts/"+strconv.FormatInt(postID, 10)+"#comments")
}

const bodyError = "Enter a comment between 1 and 3,000 characters."

func commentPath(id int64) string {
	return "/comments/" + strconv.FormatInt(id, 10)
}

func commentLocation(postID, commentID int64) string {
	return "/posts/" + strconv.FormatInt(postID, 10) + "#comment-" + strconv.FormatInt(commentID, 10)
}

func routeID(c *echo.Context) (int64, error) {
	id, valid := webhttp.PositiveID(c.Param("id"), 64)
	if !valid {
		return 0, echo.ErrNotFound
	}
	return id, nil
}

func httpError(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, errCommentNotFound), errors.Is(err, errPostNotFound):
		return echo.ErrNotFound
	case errors.Is(err, errNotAuthor):
		securitylog.Event(c, "authorization", "denied", "author_required", 0)
		return echo.ErrForbidden
	default:
		return err
	}
}
