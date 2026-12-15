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

var (
	errPostNotFound      = errors.New("post not found")
	errCommunityNotFound = errors.New("community not found")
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
	CommunityID int64
}

// List loads all posts in reverse chronological order.
func (s *Service) List(ctx context.Context, filter FeedFilter) ([]sqlc.ListPostsRow, error) {
	return s.queries.ListPosts(ctx, pgtype.Int8{Int64: filter.CommunityID, Valid: filter.CommunityID != 0})
}

// Get loads the publication, community slug, and author's username.
func (s *Service) Get(ctx context.Context, id int64) (sqlc.GetPostRow, error) {
	post, err := s.queries.GetPost(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		err = errPostNotFound
	}
	return post, err
}

// Create validates and publishes a text post in an existing community.
func (s *Service) Create(ctx context.Context, slug string, authorID int64, title, body string) (int64, error) {
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	if err := validatePost(title, body); err != nil {
		return 0, err
	}
	id, err := s.queries.CreatePost(ctx, sqlc.CreatePostParams{
		CommunitySlug: slug, AuthorID: authorID, Title: title, Body: body,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = errCommunityNotFound
	}
	return id, err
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
