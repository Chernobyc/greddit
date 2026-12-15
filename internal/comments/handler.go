package comments

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/Chernobyc/greddit/internal/webhttp"
	"github.com/Chernobyc/greddit/web/views/pages"
)

type handler struct {
	comments *Service
}

// RegisterRoutes adds the endpoint for comments and replies.
func RegisterRoutes(e *echo.Echo, service *Service) {
	h := handler{comments: service}
	formLimit := middleware.BodyLimit(40 * 1024)

	e.POST("/posts/:id/comments", h.create, auth.RequireUser, formLimit)
}

func (h *handler) create(c *echo.Context) error {
	postID, err := routeID(c)
	if err != nil {
		return err
	}
	r := c.Request()
	if err := r.ParseForm(); err != nil {
		return echo.ErrBadRequest
	}
	form := pages.CommentForm{PostID: postID, Body: r.PostForm.Get("body")}
	if parent := r.PostForm.Get("parent_id"); parent != "" {
		form.ParentID, err = strconv.ParseInt(parent, 10, 64)
		if err != nil || form.ParentID < 1 {
			return echo.ErrBadRequest
		}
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
		return httpError(err)
	}
	return webhttp.Render(c, http.StatusUnprocessableEntity, pages.CommentEditor(user.Username, form))
}

const bodyError = "Enter a comment between 1 and 3,000 characters."

func commentLocation(postID, commentID int64) string {
	return "/posts/" + strconv.FormatInt(postID, 10) + "#comment-" + strconv.FormatInt(commentID, 10)
}

func routeID(c *echo.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, echo.ErrNotFound
	}
	return id, nil
}

func httpError(err error) error {
	switch {
	case errors.Is(err, errPostNotFound):
		return echo.ErrNotFound
	default:
		return err
	}
}
