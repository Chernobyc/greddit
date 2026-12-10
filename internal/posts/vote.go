package posts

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

// GetVote loads the score and the viewer's vote. A zero viewer ID is a guest.
func (s *Service) GetVote(ctx context.Context, postID, viewerID int64) (sqlc.GetPostVoteRow, error) {
	row, err := s.queries.GetPostVote(ctx, sqlc.GetPostVoteParams{PostID: postID, ViewerID: viewerID})
	if errors.Is(err, pgx.ErrNoRows) {
		err = errPostNotFound
	}
	return row, err
}

// SetVote sets a user's vote to -1 or 1. Zero removes the vote.
func (s *Service) SetVote(ctx context.Context, postID, userID int64, value int16) (sqlc.GetPostVoteRow, error) {
	var err error
	switch value {
	case -1, 1:
		err = s.queries.SetPostVote(ctx, sqlc.SetPostVoteParams{PostID: postID, UserID: userID, Value: value})
	case 0:
		err = s.queries.DeletePostVote(ctx, sqlc.DeletePostVoteParams{PostID: postID, UserID: userID})
	default:
		return sqlc.GetPostVoteRow{}, errVoteValue
	}
	if err != nil {
		return sqlc.GetPostVoteRow{}, err
	}
	return s.GetVote(ctx, postID, userID)
}

func (h *handler) vote(c *echo.Context) error {
	id, err := postID(c)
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
	vote, err := h.posts.SetVote(r.Context(), id, auth.CurrentUser(c).ID, int16(value))
	if errors.Is(err, errVoteValue) {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, "Голос должен быть −1, 0 или 1")
	}
	if err != nil {
		return httpError(err)
	}
	if webhttp.IsHTMX(c) {
		return webhttp.Render(c, http.StatusOK, pages.VoteControl(postPath(id)+"/vote", vote.Score, vote.ViewerVote, true))
	}
	return c.Redirect(http.StatusSeeOther, postPath(id))
}
