package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chernobyc/greddit/internal/database/sqlc"
)

const (
	maya = "demo_maya"
	noah = "demo_noah"
	ava  = "demo_ava"
	eli  = "demo_eli"
	iris = "demo_iris"
	leo  = "demo_leo"

	linuxCommunity = "demo_linux"
	webCommunity   = "demo_web"
	booksCommunity = "demo_books"
	photoCommunity = "demo_photo"
)

type demoTopic struct {
	community string
	author    string
	title     string
	body      string
	score     int
	threads   []demoThread
}

type demoThread struct {
	comment string
	reply   string
}

var (
	expansionAccounts    = []string{maya, noah, ava, eli, iris, leo}
	expansionCommunities = []demoCommunitySpec{
		{linuxCommunity, noah, "Small Linux setups, homelab notes, and practical terminal tips."},
		{webCommunity, maya, "Accessible interfaces, server-rendered apps, and the details that make the web feel good."},
		{booksCommunity, iris, "Short reviews, reading notes, and books worth discussing."},
		{photoCommunity, leo, "Photo walks, editing notes, and pictures made with whatever camera you have."},
	}
)

func seedExpansion(ctx context.Context, queries *sqlc.Queries, now time.Time) error {
	userIDs, err := createDemoAccounts(ctx, queries, expansionAccounts)
	if err != nil {
		return err
	}
	for _, username := range demoAccounts {
		user, err := queries.GetPublicUser(ctx, username)
		if err != nil {
			return fmt.Errorf("load existing demo account: %w", err)
		}
		userIDs[username] = user.ID
	}

	if err := createDemoCommunities(ctx, queries, expansionCommunities, userIDs); err != nil {
		return err
	}
	communityIDs := make(map[string]int64, len(demoCommunities)+len(expansionCommunities))
	for _, batch := range [][]demoCommunitySpec{demoCommunities, expansionCommunities} {
		for _, data := range batch {
			id, err := queries.GetDemoCommunityID(ctx, data.slug)
			if err != nil {
				return fmt.Errorf("load community %s: %w", data.slug, err)
			}
			communityIDs[data.slug] = id
		}
	}

	accounts := append([]string{alice, bob}, expansionAccounts...)
	for index, topic := range expansionTopics {
		postedAt := now.Add(-time.Duration(index+1) * 7 * time.Hour)
		postID, err := queries.CreateDemoPost(ctx, sqlc.CreateDemoPostParams{
			CommunityID: communityIDs[topic.community], AuthorID: pgtype.Int8{Int64: userIDs[topic.author], Valid: true},
			Title: topic.title, Body: topic.body, CreatedAt: pgtype.Timestamptz{Time: postedAt, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("create demo post %q: %w", topic.title, err)
		}
		if err := seedTopicVotes(ctx, queries, postID, topic, index, accounts, userIDs); err != nil {
			return fmt.Errorf("vote on demo post %q: %w", topic.title, err)
		}
		if err := seedTopicDiscussion(ctx, queries, postID, topic, postedAt, index, accounts, userIDs); err != nil {
			return fmt.Errorf("create discussion for %q: %w", topic.title, err)
		}
	}

	memberships := []struct{ username, community string }{
		{bob, linuxCommunity}, {bob, webCommunity}, {alice, photoCommunity}, {alice, booksCommunity},
		{maya, goCommunity}, {maya, webCommunity}, {maya, collegeCommunity},
		{noah, goCommunity}, {noah, webCommunity}, {noah, linuxCommunity},
		{ava, collegeCommunity}, {ava, booksCommunity}, {ava, webCommunity},
		{eli, linuxCommunity}, {eli, goCommunity},
		{iris, booksCommunity}, {iris, photoCommunity},
		{leo, photoCommunity}, {leo, webCommunity},
	}
	for _, membership := range memberships {
		if err := queries.CreateDemoSubscription(ctx, sqlc.CreateDemoSubscriptionParams{
			UserID: userIDs[membership.username], CommunityID: communityIDs[membership.community],
		}); err != nil {
			return fmt.Errorf("add a demo subscription: %w", err)
		}
	}
	return nil
}

func seedTopicVotes(ctx context.Context, queries *sqlc.Queries, postID int64, topic demoTopic, index int, accounts []string, userIDs map[string]int64) error {
	remaining, value := topic.score, int16(1)
	if remaining < 0 {
		remaining, value = -remaining, -1
	}
	for offset := 0; offset < len(accounts) && remaining > 0; offset++ {
		voter := accounts[(index+offset)%len(accounts)]
		if voter == topic.author {
			continue
		}
		if err := queries.CreateDemoPostVote(ctx, sqlc.CreateDemoPostVoteParams{PostID: postID, UserID: userIDs[voter], Value: value}); err != nil {
			return err
		}
		remaining--
	}
	if remaining != 0 {
		return fmt.Errorf("score %d requires more voters than the demo provides", topic.score)
	}
	return nil
}

func seedTopicDiscussion(ctx context.Context, queries *sqlc.Queries, postID int64, topic demoTopic, postedAt time.Time, index int, accounts []string, userIDs map[string]int64) error {
	for position, thread := range topic.threads {
		reader := (index + position + 1) % len(accounts)
		if accounts[reader] == topic.author {
			reader = (reader + 1) % len(accounts)
		}

		commentedAt := postedAt.Add(time.Duration(position+1) * time.Hour)
		root, err := queries.CreateDemoComment(ctx, sqlc.CreateDemoCommentParams{
			PostID: postID, AuthorID: pgtype.Int8{Int64: userIDs[accounts[reader]], Valid: true}, Body: thread.comment,
			CreatedAt: pgtype.Timestamptz{Time: commentedAt, Valid: true},
		})
		if err != nil {
			return err
		}
		if err := queries.CreateDemoCommentVote(ctx, sqlc.CreateDemoCommentVoteParams{
			CommentID: root, UserID: userIDs[topic.author], Value: 1,
		}); err != nil {
			return err
		}
		if thread.reply == "" {
			continue
		}

		reply, err := queries.CreateDemoComment(ctx, sqlc.CreateDemoCommentParams{
			PostID: postID, AuthorID: pgtype.Int8{Int64: userIDs[topic.author], Valid: true}, Body: thread.reply,
			ParentID:  pgtype.Int8{Int64: root, Valid: true},
			CreatedAt: pgtype.Timestamptz{Time: commentedAt.Add(45 * time.Minute), Valid: true},
		})
		if err != nil {
			return err
		}
		if err := queries.CreateDemoCommentVote(ctx, sqlc.CreateDemoCommentVoteParams{
			CommentID: reply, UserID: userIDs[accounts[reader]], Value: 1,
		}); err != nil {
			return err
		}
	}
	return nil
}
