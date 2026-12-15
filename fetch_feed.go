package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"time"

	// "fmt"
	"io"
	"net/http"

	"github.com/AbdullahOmar20/gator/internal/database"
	"github.com/google/uuid"
)

type RSSFeed struct {
	Channel struct {
		Title    string `xml:"title"`
		AtomLink struct {
			Href string `xml:"href,attr"`
		} `xml:"http://www.w3.org/2005/Atom link"`
		Link        string        `xml:"link"`
		Description string        `xml:"description"`
		Items       []RSSFeedItem `xml:"item"`
	} `xml:"channel"`
}

type RSSFeedItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, url string) (*RSSFeed, error) {
	client := &http.Client{}

	request, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	request.Header.Set("User-Agent", "gator")

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}

	// response, err := http.Get(url)
	// if err != nil {
	// 	return nil, err
	// }
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: unexpected status %s", url, response.Status)
	}

	responseBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	// fmt.Println(string(responseBytes) + url)

	feed := &RSSFeed{}
	err = xml.Unmarshal(responseBytes, feed)
	if err != nil {
		return nil, err
	}

	return feed, nil

}

func scrapeFeeds(ctx context.Context, s *state, user database.User) error {
	feed, err := s.db.GetNextFeedToFetch(ctx, user.Name)
	if err != nil {
		return err
	}

	err = s.db.MarkFeedFetched(ctx, feed.ID)
	if err != nil {
		return err
	}

	fetchedFeed, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return err
	}

	for _, ff := range fetchedFeed.Channel.Items {
		parsedTime, valid := parsePubDate(ff.PubDate)
		err = s.db.CreatePost(ctx, database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title: html.UnescapeString(ff.Title),
			Description: sql.NullString{String: html.UnescapeString(ff.Description), Valid: true},
			Url: ff.Link,
			PublishedAt: sql.NullTime{Time: parsedTime, Valid: valid},
			FeedID: feed.ID,
		})
		if err != nil && err.Error() != "Url already exists" {
			return err
		}

	}

	return nil
}

// parsePubDate parses the common RSS/Atom date formats.
func parsePubDate(s string) (time.Time, bool) {
	layouts := []string{time.RFC1123Z, time.RFC1123, time.RFC3339, time.RFC822Z, time.RFC822}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
