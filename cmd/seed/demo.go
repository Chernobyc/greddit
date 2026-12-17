package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
)

const (
	demoPassword     = "greddit-demo-local" //nolint:gosec // Public credential for local demo accounts.
	alice            = "demo_alice"
	bob              = "demo_bob"
	goCommunity      = "demo_golang"
	collegeCommunity = "demo_college"
)

type demoCommunitySpec struct {
	slug        string
	creator     string
	description string
}

var (
	demoAccounts    = []string{alice, bob}
	demoCommunities = []demoCommunitySpec{
		{goCommunity, alice, "Go questions, small examples, and code reviews."},
		{collegeCommunity, bob, "Notes from college projects and demo days."},
	}
	errDemoConflict = errors.New("demo usernames or community names are already in use")
)

func demoBatchExists(ctx context.Context, queries *sqlc.Queries, accounts []string, communities []demoCommunitySpec) (bool, error) {
	accountsFound := 0
	for _, username := range accounts {
		user, err := queries.GetUserByUsername(ctx, username)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return false, fmt.Errorf("check demo account: %w", err)
		}
		if !auth.VerifyPassword(user.PasswordHash, demoPassword) {
			return false, errDemoConflict
		}
		accountsFound++
	}
	if accountsFound == 0 {
		return false, nil
	}
	if accountsFound != len(accounts) {
		return false, errDemoConflict
	}
	for _, demo := range communities {
		community, err := queries.GetCommunity(ctx, demo.slug)
		if errors.Is(err, pgx.ErrNoRows) {
			return false, errDemoConflict
		}
		if err != nil {
			return false, fmt.Errorf("check demo community: %w", err)
		}
		if community.Creator != demo.creator {
			return false, errDemoConflict
		}
	}
	return true, nil
}

func createDemoAccounts(ctx context.Context, queries *sqlc.Queries, accounts []string) (map[string]int64, error) {
	userIDs := make(map[string]int64, len(accounts))
	for _, username := range accounts {
		_, digest := auth.NewRecoveryCode()
		rows, err := queries.CreateUser(ctx, sqlc.CreateUserParams{
			Username: username, PasswordHash: auth.HashPassword(demoPassword), RecoveryHash: digest,
		})
		if err != nil {
			return nil, fmt.Errorf("create demo account: %w", err)
		}
		if rows == 0 {
			return nil, errDemoConflict
		}
		user, err := queries.GetPublicUser(ctx, username)
		if err != nil {
			return nil, fmt.Errorf("load demo account: %w", err)
		}
		userIDs[username] = user.ID
	}
	return userIDs, nil
}

func createDemoCommunities(ctx context.Context, queries *sqlc.Queries, communities []demoCommunitySpec, userIDs map[string]int64) error {
	for _, demo := range communities {
		rows, err := queries.CreateCommunity(ctx, sqlc.CreateCommunityParams{
			Slug: demo.slug, Description: demo.description, CreatorID: pgtype.Int8{Int64: userIDs[demo.creator], Valid: true},
		})
		if err != nil {
			return fmt.Errorf("create demo community: %w", err)
		}
		if rows == 0 {
			return errDemoConflict
		}
	}
	return nil
}

func seedDemo(ctx context.Context, queries *sqlc.Queries) error {
	userIDs, err := createDemoAccounts(ctx, queries, demoAccounts)
	if err != nil {
		return err
	}
	if err := createDemoCommunities(ctx, queries, demoCommunities, userIDs); err != nil {
		return err
	}

	aliceID, bobID := userIDs[alice], userIDs[bob]
	goPost, err := queries.CreatePost(ctx, sqlc.CreatePostParams{
		AuthorID: pgtype.Int8{Int64: aliceID, Valid: true}, CommunitySlug: goCommunity, Title: "Where should a Go request timeout live?",
		Body: "I am building a small Echo app. Should I give each database query its own timeout or set one for the entire request?",
	})
	if err != nil {
		return fmt.Errorf("create Go discussion: %w", err)
	}
	collegePost, err := queries.CreatePost(ctx, sqlc.CreatePostParams{
		AuthorID: pgtype.Int8{Int64: bobID, Valid: true}, CommunitySlug: collegeCommunity, Title: "What should we show on demo day?",
		Body: "We have five minutes. I would start with the main workflow and show the database schema after that.",
	})
	if err != nil {
		return fmt.Errorf("create college announcement: %w", err)
	}

	root, err := queries.CreateComment(ctx, sqlc.CreateCommentParams{
		PostID: goPost, AuthorID: pgtype.Int8{Int64: bobID, Valid: true},
		Body: "Start with a deadline for the request and pass its context to pgx. That also cancels the query when the client disconnects.",
	})
	if err != nil {
		return fmt.Errorf("create demo comment: %w", err)
	}
	reply, err := queries.CreateComment(ctx, sqlc.CreateCommentParams{
		PostID: goPost, AuthorID: pgtype.Int8{Int64: aliceID, Valid: true}, ParentID: pgtype.Int8{Int64: root, Valid: true},
		Body: "That keeps the handler simpler. I'll check what happens when the request is cancelled during a query.",
	})
	if err != nil {
		return fmt.Errorf("create demo reply: %w", err)
	}

	if err := queries.SetPostVote(ctx, sqlc.SetPostVoteParams{PostID: goPost, UserID: bobID, Value: 1}); err != nil {
		return fmt.Errorf("add a demo post vote: %w", err)
	}
	if err := queries.SetPostVote(ctx, sqlc.SetPostVoteParams{PostID: collegePost, UserID: aliceID, Value: -1}); err != nil {
		return fmt.Errorf("add a demo post vote: %w", err)
	}
	if err := queries.SetCommentVote(ctx, sqlc.SetCommentVoteParams{CommentID: root, UserID: aliceID, Value: 1}); err != nil {
		return fmt.Errorf("add a demo comment vote: %w", err)
	}
	if err := queries.SetCommentVote(ctx, sqlc.SetCommentVoteParams{CommentID: reply, UserID: bobID, Value: 1}); err != nil {
		return fmt.Errorf("add a demo comment vote: %w", err)
	}

	for _, membership := range []struct {
		userID int64
		slug   string
	}{{bobID, goCommunity}, {aliceID, collegeCommunity}} {
		community, err := queries.GetCommunity(ctx, membership.slug)
		if err != nil {
			return fmt.Errorf("load demo community: %w", err)
		}
		if err := queries.Subscribe(ctx, sqlc.SubscribeParams{UserID: membership.userID, CommunityID: community.ID}); err != nil {
			return fmt.Errorf("add a demo subscription: %w", err)
		}
	}
	return nil
}
