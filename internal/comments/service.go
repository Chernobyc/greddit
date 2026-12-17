// Package comments manages post discussions and comment authorship.
package comments

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
)

const maxBodyLength = 3000

var (
	errCommentNotFound = errors.New("comment not found")
	errPostNotFound    = errors.New("post not found")
	errNotAuthor       = errors.New("user is not the author")
	errInvalidParent   = errors.New("invalid parent comment")
	errBody            = errors.New("invalid comment body")
)

// Thread contains a top-level comment and its direct replies in display order.
type Thread struct {
	Root    sqlc.ListCommentsRow
	Replies []sqlc.ListCommentsRow
}

// Service reads discussions and enforces the rules for creating and changing comments.
type Service struct {
	queries *sqlc.Queries
}

// NewService uses the given queries for comment operations.
func NewService(queries *sqlc.Queries) *Service {
	return &Service{queries: queries}
}

// List loads the threads and viewer's votes for one post. A zero viewer ID is a guest.
func (s *Service) List(ctx context.Context, postID, viewerID int64) ([]Thread, error) {
	rows, err := s.queries.ListComments(ctx, sqlc.ListCommentsParams{PostID: postID, ViewerID: viewerID})
	if err != nil {
		return nil, err
	}
	var threads []Thread
	roots := make(map[int64]int)
	for _, row := range rows {
		if !row.ParentID.Valid {
			roots[row.ID] = len(threads)
			threads = append(threads, Thread{Root: row})
		}
	}
	for _, row := range rows {
		if row.ParentID.Valid {
			index, ok := roots[row.ParentID.Int64]
			if ok {
				threads[index].Replies = append(threads[index].Replies, row)
			}
		}
	}
	return threads, nil
}

// Create adds a top-level comment or a reply to a top-level comment on the same post.
func (s *Service) Create(ctx context.Context, postID, parentID, authorID int64, body string) (int64, error) {
	body = strings.TrimSpace(body)
	if !validBody(body) {
		return 0, errBody
	}
	id, err := s.queries.CreateComment(ctx, sqlc.CreateCommentParams{
		PostID: postID, ParentID: pgtype.Int8{Int64: parentID, Valid: parentID != 0},
		AuthorID: pgtype.Int8{Int64: authorID, Valid: true}, Body: body,
	})
	if !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	_, err = s.queries.GetPost(ctx, postID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errPostNotFound
	}
	if err != nil {
		return 0, err
	}
	return 0, errInvalidParent
}

func (s *Service) getForAuthor(ctx context.Context, id, authorID int64) (sqlc.GetCommentRow, error) {
	comment, err := s.queries.GetComment(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.GetCommentRow{}, errCommentNotFound
	}
	if err != nil {
		return sqlc.GetCommentRow{}, err
	}
	if comment.AuthorID != authorID {
		return sqlc.GetCommentRow{}, errNotAuthor
	}
	return comment, nil
}

// Update changes the text of the author's comment and returns the post ID.
func (s *Service) Update(ctx context.Context, id, authorID int64, body string) (int64, error) {
	body = strings.TrimSpace(body)
	if !validBody(body) {
		return 0, errBody
	}
	postID, err := s.queries.UpdateComment(ctx, sqlc.UpdateCommentParams{ID: id, AuthorID: pgtype.Int8{Int64: authorID, Valid: true}, Body: body})
	return postID, s.mutationError(ctx, id, authorID, err)
}

// Delete removes the author's comment and returns the post ID. Replies become top-level comments.
func (s *Service) Delete(ctx context.Context, id, authorID int64) (int64, error) {
	postID, err := s.queries.DeleteComment(ctx, sqlc.DeleteCommentParams{ID: id, AuthorID: pgtype.Int8{Int64: authorID, Valid: true}})
	return postID, s.mutationError(ctx, id, authorID, err)
}

func (s *Service) mutationError(ctx context.Context, id, authorID int64, err error) error {
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err = s.getForAuthor(ctx, id, authorID)
	if err != nil {
		return err
	}
	return errCommentNotFound
}

func validBody(body string) bool {
	return body != "" && utf8.ValidString(body) && !strings.ContainsRune(body, 0) &&
		utf8.RuneCountInString(body) <= maxBodyLength
}
