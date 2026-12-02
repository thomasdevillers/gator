package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/thomasdevillers/aggregator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) > 1 {
		return fmt.Errorf("usage: browse [limit]")
	}
	limit := int64(2)
	if len(cmd.arguments) == 1 {
		parsed, err := strconv.ParseInt(cmd.arguments[0], 10, 32)
		if err != nil || parsed <= 0 {
			return fmt.Errorf("limit must be a positive integer")
		}
		limit = parsed
	}

	posts, err := s.db.GetPosts(context.Background(), database.GetPostsParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("get posts: %w", err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n%s\n%s\nPublished: %s\n\n",
			post.Title, post.Url, post.Description, post.PublishedAt.Format("2006-01-02 15:04:05"))
	}
	return nil
}
