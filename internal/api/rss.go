package api

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/thomasdevillers/aggregator/internal/models"
)

func FetchFeed(ctx context.Context, feedURL string) (*models.RSSFeed, error) {
	client := &http.Client{Timeout: 30 * time.Second}

	request, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return &models.RSSFeed{}, err
	}

	request.Header.Set("User-Agent", "gator")

	res, err := client.Do(request)
	if err != nil {
		return &models.RSSFeed{}, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("fetch feed: HTTP %s", res.Status)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return &models.RSSFeed{}, err
	}

	var rss models.RSSFeed

	if err := xml.Unmarshal(body, &rss); err != nil {
		return nil, fmt.Errorf("decode feed: %w", err)
	}

	return &rss, nil
}
