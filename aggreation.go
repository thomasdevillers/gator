package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"time"

	"github.com/google/uuid"
	"github.com/thomasdevillers/aggregator/internal/api"
	"github.com/thomasdevillers/aggregator/internal/database"
	"github.com/thomasdevillers/aggregator/internal/models"
)

func scrapeFeeds(s *state) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	err = s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return err
	}
	feed, err := fetchFeed(nextFeed.Url)
	if err != nil {
		return fmt.Errorf("fetch feed %q: %w", nextFeed.Url, err)
	}
	for _, item := range feed.Channel.Item {
		now := time.Now().UTC()
		publishedAt := now
		for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339} {
			if parsed, err := time.Parse(layout, item.PubDate); err == nil {
				publishedAt = parsed
				break
			}
		}
		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   now,
			UpdatedAt:   now,
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: publishedAt,
			FeedID:      nextFeed.ID,
		}
		if _, err := s.db.CreatePost(context.Background(), params); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("save post %q: %w", item.Link, err)
		}
	}
	return nil
}

func fetchFeed(feedURL string) (*models.RSSFeed, error) {
	var rss *models.RSSFeed

	rss, err := api.FetchFeed(context.Background(), feedURL)

	if err != nil {
		return &models.RSSFeed{}, err
	}

	rss.Channel.Title = html.UnescapeString(rss.Channel.Title)
	rss.Channel.Description = html.UnescapeString(rss.Channel.Description)

	for i := range rss.Channel.Item {
		item := &rss.Channel.Item[i]

		item.Title = html.UnescapeString(item.Title)
		item.Description = html.UnescapeString(item.Description)
	}
	return rss, nil
}
