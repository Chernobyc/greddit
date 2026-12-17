// Package posts manages text publications, authorship, and public feeds.
package posts

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
)

const pageSize = 20

var (
	errAuthorDeleted     = errors.New("account deleted")
	errAuthorNotFound    = errors.New("author not found")
	errPostNotFound      = errors.New("post not found")
	errCommunityNotFound = errors.New("community not found")
	errNotAuthor         = errors.New("user is not the author")
	errTitle             = errors.New("invalid post title")
	errBody              = errors.New("invalid post body")
)

// Service queries public posts and enforces authorship when changing a post.
type Service struct {
	queries *sqlc.Queries
}

// NewService uses the given queries for post operations.
func NewService(queries *sqlc.Queries) *Service {
	return &Service{queries: queries}
}

// FeedFilter determines which posts a page contains and how they are ordered.
type FeedFilter struct {
	ViewerID          int64
	CommunityID       int64
	AuthorID          int64
	Page              int64
	SubscriptionsOnly bool
	SortByScore       bool
}

// List loads a page and reports whether more posts are available.
func (s *Service) List(ctx context.Context, filter FeedFilter) ([]sqlc.ListPostsRow, bool, error) {
	rows, err := s.queries.ListPosts(ctx, sqlc.ListPostsParams{
		ViewerID:          filter.ViewerID,
		CommunityID:       pgtype.Int8{Int64: filter.CommunityID, Valid: filter.CommunityID != 0},
		AuthorID:          pgtype.Int8{Int64: filter.AuthorID, Valid: filter.AuthorID != 0},
		SubscriptionsOnly: filter.SubscriptionsOnly,
		SortByScore:       filter.SortByScore,
		PageOffset:        (filter.Page - 1) * pageSize,
		PageSize:          pageSize + 1,
	})
	if len(rows) > pageSize {
		return rows[:pageSize], true, err
	}
	return rows, false, err
}

// GetAuthor loads the public identity used to display a user's publications.
func (s *Service) GetAuthor(ctx context.Context, username string) (sqlc.GetPublicUserRow, error) {
	author, err := s.queries.GetPublicUser(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		deleted, lookupErr := s.queries.IsDeletedProfile(ctx, username)
		if lookupErr != nil {
			return author, lookupErr
		}
		if deleted {
			return author, errAuthorDeleted
		}
		err = errAuthorNotFound
	}
	return author, err
}

// Get loads the publication, community slug, and author's username.
func (s *Service) Get(ctx context.Context, id int64) (sqlc.GetPostRow, error) {
	post, err := s.queries.GetPost(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		err = errPostNotFound
	}
	return post, err
}

// GetForAuthor loads a post only if the given user can change it.
func (s *Service) GetForAuthor(ctx context.Context, id, authorID int64) (sqlc.GetPostRow, error) {
	post, err := s.Get(ctx, id)
	if err != nil {
		return sqlc.GetPostRow{}, err
	}
	if post.Post.AuthorID.Int64 != authorID {
		return sqlc.GetPostRow{}, errNotAuthor
	}
	return post, nil
}

// Create validates and publishes a text post in an existing community.
func (s *Service) Create(ctx context.Context, slug string, authorID int64, title, body string) (int64, error) {
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	if err := validatePost(title, body); err != nil {
		return 0, err
	}
	id, err := s.queries.CreatePost(ctx, sqlc.CreatePostParams{
		CommunitySlug: slug, AuthorID: pgtype.Int8{Int64: authorID, Valid: true}, Title: title, Body: body,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = errCommunityNotFound
	}
	return id, err
}

// Update validates the text and updates the post if the user still owns it.
func (s *Service) Update(ctx context.Context, id, authorID int64, title, body string) error {
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	if err := validatePost(title, body); err != nil {
		return err
	}
	rows, err := s.queries.UpdatePost(ctx, sqlc.UpdatePostParams{
		ID: id, AuthorID: pgtype.Int8{Int64: authorID, Valid: true}, Title: title, Body: body,
	})
	if err != nil || rows != 0 {
		return err
	}
	_, err = s.GetForAuthor(ctx, id, authorID)
	return err
}

// Delete removes a post if it belongs to the given author.
func (s *Service) Delete(ctx context.Context, id, authorID int64) error {
	rows, err := s.queries.DeletePost(ctx, sqlc.DeletePostParams{ID: id, AuthorID: pgtype.Int8{Int64: authorID, Valid: true}})
	if err != nil || rows != 0 {
		return err
	}
	_, err = s.GetForAuthor(ctx, id, authorID)
	return err
}

func validatePost(title, body string) error {
	if !validText(title, 200) {
		return errTitle
	}
	if !validText(body, 10_000) {
		return errBody
	}
	return nil
}

func validText(text string, maxLength int) bool {
	return text != "" && utf8.ValidString(text) && !strings.ContainsRune(text, 0) &&
		utf8.RuneCountInString(text) <= maxLength
}
