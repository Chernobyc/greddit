// Package communities manages public communities and their directory.
package communities

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
)

// ErrNotFound reports that no community has the requested slug.
var ErrNotFound = errors.New("community not found")

var (
	errSlugFormat        = errors.New("invalid community slug")
	errSlugTaken         = errors.New("community slug already taken")
	errDescriptionLength = errors.New("community description is too long")
	slugPattern          = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)
)

const maxDescriptionLength = 1000

// ValidSlug reports whether slug has the format accepted at creation.
func ValidSlug(slug string) bool {
	return slugPattern.MatchString(slug)
}

// Service reads the community directory and creates communities in PostgreSQL.
type Service struct {
	queries *sqlc.Queries
}

// NewService uses the given queries for community operations.
func NewService(queries *sqlc.Queries) *Service {
	return &Service{queries: queries}
}

// Get loads a community and the name of its creator by slug.
func (s *Service) Get(ctx context.Context, slug string) (sqlc.GetCommunityRow, error) {
	community, err := s.queries.GetCommunity(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return community, err
}

// List returns public communities in slug order.
func (s *Service) List(ctx context.Context) ([]sqlc.ListCommunitiesRow, error) {
	return s.queries.ListCommunities(ctx)
}

// Create validates the slug and description and reserves the slug for one community.
func (s *Service) Create(ctx context.Context, slug, description string, creatorID int64) error {
	if !ValidSlug(slug) {
		return errSlugFormat
	}
	description = strings.TrimSpace(description)
	if !utf8.ValidString(description) || strings.ContainsRune(description, 0) ||
		utf8.RuneCountInString(description) > maxDescriptionLength {
		return errDescriptionLength
	}
	rows, err := s.queries.CreateCommunity(ctx, sqlc.CreateCommunityParams{
		Slug: slug, Description: description, CreatorID: pgtype.Int8{Int64: creatorID, Valid: true},
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return errSlugTaken
	}
	return nil
}

// IsSubscribed reports whether the user follows the given community.
func (s *Service) IsSubscribed(ctx context.Context, userID, communityID int64) (bool, error) {
	return s.queries.IsSubscribed(ctx, sqlc.IsSubscribedParams{UserID: userID, CommunityID: communityID})
}

// SetSubscription applies the requested subscription state.
func (s *Service) SetSubscription(ctx context.Context, slug string, userID int64, wantSubscribed bool) error {
	community, err := s.Get(ctx, slug)
	if err != nil {
		return err
	}
	if wantSubscribed {
		return s.queries.Subscribe(ctx, sqlc.SubscribeParams{UserID: userID, CommunityID: community.ID})
	}
	return s.queries.Unsubscribe(ctx, sqlc.UnsubscribeParams{UserID: userID, CommunityID: community.ID})
}
