package main

import (
	"time"

	"github.com/google/uuid"
	"github.com/vinitkumar01/go-web-scraper/internal/database"
)

type user struct {
	ID         uuid.UUID `json:"id"`
	Username   string    `json:"username"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
	ApiKey     string    `json:"api_key"`
}

type feed struct {
	ID         uuid.UUID `json:"id"`
	FeedName   string    `json:"feed_name"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
	Url        string    `json:"url"`
	UserId     uuid.UUID `json:"user_id"`
}

type feedFollow struct {
	ID         uuid.UUID `json:"id"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
	UserId     uuid.UUID `json:"user_id"`
	FeedId     uuid.UUID `json:"feed_id"`
}

func databaseUserToUser(dbUser database.User) user {
	return user{
		ID:         dbUser.ID,
		Username:   dbUser.Username,
		Created_at: dbUser.CreatedAt,
		Updated_at: dbUser.UpdatedAt,
		ApiKey:     dbUser.ApiKey,
	}
}

func databaseFeedToFeed(dbFeed database.Feed) feed {
	return feed{
		ID:         dbFeed.ID,
		FeedName:   dbFeed.FeedName,
		Created_at: dbFeed.CreatedAt,
		Updated_at: dbFeed.UpdatedAt,
		Url:        dbFeed.Url,
		UserId:     dbFeed.UserID,
	}
}

func databaseFeedsToFeeds(dbFeeds []database.Feed) []feed {
	feeds := []feed{}
	for _, dbFeed := range dbFeeds {
		feeds = append(feeds, databaseFeedToFeed(dbFeed))
	}

	return feeds
}

func databaseFeedFollowToFeedFollow(dbFeedFollow database.FeedFollow) feedFollow {
	return feedFollow{
		ID:         dbFeedFollow.ID,
		Created_at: dbFeedFollow.CreatedAt,
		Updated_at: dbFeedFollow.UpdatedAt,
		UserId:     dbFeedFollow.UserID,
		FeedId:     dbFeedFollow.FeedID,
	}
}

func databaseFeedFollowsToFeedFollows(dbFeedFollows []database.FeedFollow) []feedFollow {
	feedFollows := []feedFollow{}
	for _, dbFeedFollow := range dbFeedFollows {
		feedFollows = append(feedFollows, databaseFeedFollowToFeedFollow(dbFeedFollow))
	}

	return feedFollows
}
