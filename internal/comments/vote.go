package comments

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v5"

	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/Chernobyc/greddit/internal/database/sqlc"
	"github.com/Chernobyc/greddit/internal/webhttp"
	"github.com/Chernobyc/greddit/web/views/pages"
)

var errVoteValue = errors.New("invalid vote value")

// SetVote sets a user's vote to -1 or 1. Zero removes the vote.
func (s *Service) SetVote(ctx context.Context, commentID, userID int64, value int16) (sqlc.GetCommentVoteRow, error) {
	var err error
	switch value {
	case -1, 1:
		err = s.queries.SetCommentVote(ctx, sqlc.SetCommentVoteParams{CommentID: commentID, UserID: userID, Value: value})
	case 0:
		err = s.queries.DeleteCommentVote(ctx, sqlc.DeleteCommentVoteParams{CommentID: commentID, UserID: userID})
	default:
		return sqlc.GetCommentVoteRow{}, errVoteValue
	}
	if err != nil {
		return sqlc.GetCommentVoteRow{}, err
	}
	vote, err := s.queries.GetCommentVote(ctx, sqlc.GetCommentVoteParams{CommentID: commentID, ViewerID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		err = errCommentNotFound
	}
	return vote, err
}

func (h *handler) vote(c *echo.Context) error {
	id, err := routeID(c)
	if err != nil {
		return err
	}
	r := c.Request()
	if err := r.ParseForm(); err != nil {
		return echo.ErrBadRequest
	}
	value, err := strconv.ParseInt(r.PostForm.Get("value"), 10, 16)
	if err != nil {
		return echo.ErrBadRequest
	}
	action := commentPath(id) + "/vote"
	vote, err := h.comments.SetVote(r.Context(), id, auth.CurrentUser(c).ID, int16(value))
	if errors.Is(err, errVoteValue) {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, "Голос должен быть −1, 0 или 1")
	}
	if err != nil {
		return httpError(err)
	}
	if webhttp.IsHTMX(c) {
		return webhttp.Render(c, http.StatusOK, pages.VoteControl(action, vote.Score, vote.ViewerVote, true))
	}
	return c.Redirect(http.StatusSeeOther, commentLocation(vote.PostID, id))
}
