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
	errPostNotFound  = errors.New("post not found")
	errInvalidParent = errors.New("invalid parent comment")
	errBody          = errors.New("invalid comment body")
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

// List loads the threads for one post.
func (s *Service) List(ctx context.Context, postID int64) ([]Thread, error) {
	rows, err := s.queries.ListComments(ctx, postID)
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
		AuthorID: authorID, Body: body,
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

func validBody(body string) bool {
	return body != "" && utf8.ValidString(body) && !strings.ContainsRune(body, 0) &&
		utf8.RuneCountInString(body) <= maxBodyLength
}
