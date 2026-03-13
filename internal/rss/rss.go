package rss

import (
    "context"
    "encoding/xml"
    "fmt"
    "html"
    "net/http"
    "io"
    "time"
    "strings"
    "database/sql"
    "gator/internal/database"
    "github.com/google/uuid"
)

type RSSFeed struct {
    Channel struct {
        Title       string    `xml:"title"`
        Link        string    `xml:"link"`
        Description string    `xml:"description"`
        Item        []RSSItem `xml:"item"` 
    } `xml:"channel"`
}

type RSSItem struct {
    Title       string `xml:"title"`
    Link        string `xml:"link"`
    Description string `xml:"description"`
    PubDate     string `xml:"pubDate"`
}

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
    request, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
    if err != nil {
        return nil, fmt.Errorf("Error creating GET request: %v", err)
    }

    request.Header.Set("User-Agent", "gator")

    client := http.Client{}
    response, err := client.Do(request)
    if err != nil {
        return nil, fmt.Errorf("Error connecting to RSS feed: %v", err)
    }
    defer response.Body.Close()

    if response.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("Error, got status code: %v", response.StatusCode)
    }

    data, err := io.ReadAll(response.Body) 
    if err != nil {
        return nil, fmt.Errorf("Error reading response body: %v", err)
    }

    var feed RSSFeed
    err = xml.Unmarshal(data, &feed)
    if err != nil {
        return nil, fmt.Errorf("Error during Unmarshal(): %v", err)
    }

    feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
    feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
    for i := range feed.Channel.Item {
        feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
        feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
    }

    return &feed, nil
}

func savePost(db *database.Queries, feed database.Feed, item *RSSItem) error {
    ctx := context.Background()

    published_at := sql.NullTime{}
    t, err := time.Parse(time.RFC1123Z, item.PubDate)
    if err == nil {
        published_at = sql.NullTime{
            Time: t,
            Valid: true,
        }
    }

    id := uuid.New()
    created_at := time.Now()
    updated_at := created_at
    description := sql.NullString{
        String: item.Description,
        Valid: true,
    }

    _, err = db.CreatePost(ctx, database.CreatePostParams{
        ID:          id,
        CreatedAt:   created_at,
        UpdatedAt:   updated_at,
        FeedID:      feed.ID,
        Title:       item.Title,
        Description: description,
        Url:         item.Link,
        PublishedAt: published_at,
    })

    if err != nil {
        if !strings.Contains(err.Error(), "duplicate key value violates") {
            fmt.Printf("Couldn't add post to DB: %v\n", err)
        }
    }
    return nil
}

func ScrapeFeed(db *database.Queries, feed database.Feed) error {
    ctx := context.Background()

    _, err := db.MarkFeedFetched(ctx, feed.ID)
    if err != nil {
        return fmt.Errorf("Error marking feed %s as fetched: %v", feed.Name, err)
    }

    data, err := FetchFeed(ctx, feed.Url)
    if err != nil {
        return fmt.Errorf("Error fetching feed %s: %v", feed.Name, err)
    }

    for _, item := range data.Channel.Item {
        err = savePost(db, feed, &item)
        if err != nil {
            return err
        }
    }
    
    fmt.Printf("Collected %v posts from feed %s\n", len(data.Channel.Item), feed.Name)
    return nil
}
