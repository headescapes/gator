package main

import _ "github.com/lib/pq"

import (
    "context"
    "time"
    "fmt"
    "strconv"
    "gator/internal/database"
    "gator/internal/rss"
    "github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
    if len(cmd.Args) == 0 {
        return fmt.Errorf("Login missing username argument.")
    }

    username := cmd.Args[0]

    ctx := context.Background()
    _, err := s.DB.GetUser(ctx, username) 
    if err != nil {
        return fmt.Errorf("User %v does not exist.", username)
    }

    err = s.Cfg.SetUser(username)
    if err != nil {
        return err
    }
    fmt.Printf("Username has been set to: %s\n", s.Cfg.CurrentUserName)
    return nil
}

func handlerRegister(s *state, cmd command) error {
    if len(cmd.Args) == 0 {
        return fmt.Errorf("Register missing username argument.")
    }
    username := cmd.Args[0]
    ctx := context.Background()

    _, err := s.DB.GetUser(ctx, username) 
    if err == nil {
        return fmt.Errorf("User %v already exists.", username)
    }

    id := uuid.New()
    created_at := time.Now()
    updated_at := created_at
    

    _, err = s.DB.CreateUser(ctx, database.CreateUserParams{
        ID: id,
        CreatedAt: created_at,
        UpdatedAt: updated_at,
        Name: username,
    })
    if err != nil {
        return fmt.Errorf("Failed to create new user: %v", err)
    }
    
    err = s.Cfg.SetUser(username)
    if err != nil {
        return fmt.Errorf("Failed to set user in config: %v", err)
    }

    fmt.Printf("User %s created successfully.\n", username)

    user, _ := s.DB.GetUser(ctx, username)
    fmt.Printf("User data: %s\n", user)

    return nil
}

func handlerReset(s *state, cmd command) error {
    ctx := context.Background()
    err := s.DB.DeleteUsers(ctx)
    if err != nil {
        return fmt.Errorf("Could not delete users: %v", err)
    }
    fmt.Println("Users deleted successfully.")
    return nil
}

func handlerUsers(s *state, cmd command) error {
    ctx := context.Background()
    users, err := s.DB.GetUsers(ctx)
    if err != nil {
        return fmt.Errorf("Could not retrieve users list: %v", err)
    }
    for _, v := range users {
        if s.Cfg.CurrentUserName == v {
            fmt.Printf("* %s (current)\n", v)
        } else {
            fmt.Printf("* %s\n", v)
        }
    }
    return nil
}

func handlerAgg(s *state, cmd command) error {
    if len(cmd.Args) < 1 {
        return fmt.Errorf("Command requires an interval argument (e.g. 1s, 1m, 1h)")
    }
    refresh := cmd.Args[0]
    ctx := context.Background()

    interval, err := time.ParseDuration(refresh)
    if err != nil {
        return fmt.Errorf("Could not set refresh interval: %v", err)
    }

    fmt.Printf("Collecting feeds every %s...\n", interval)

    ticker := time.NewTicker(interval)

    for ; ; <-ticker.C {
        feed, err := s.DB.GetNextFeedToFetch(ctx)
        if err != nil {
            return fmt.Errorf("Error fetching feed: %v", err)
        }
        err = rss.ScrapeFeed(s.DB, feed)
        if err != nil {
            return err
        }
    }
    return nil
}

func handlerAddfeed(s *state, cmd command, user database.User) error {
    if len(cmd.Args) < 2 {
        return fmt.Errorf("Command addfeed requires name and url arguments")
    }
    name := cmd.Args[0]
    url := cmd.Args[1]
    ctx := context.Background()
    id := uuid.New()
    created_at := time.Now()
    updated_at := created_at

    feed, err := s.DB.CreateFeed(ctx, database.CreateFeedParams{
        ID: id,
        CreatedAt: created_at,
        UpdatedAt: updated_at,
        Name: name,
        Url: url,
        UserID: user.ID,
    })
    if err != nil {
        return fmt.Errorf("Failed to add feed: %v", err)
    }

    // fmt.Println(feed)

    ff_id := uuid.New()
    ff_created_at := time.Now()
    ff_updated_at := created_at

    _, err = s.DB.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
        ID: ff_id,
        CreatedAt: ff_created_at,
        UpdatedAt: ff_updated_at,
        UserID: user.ID,
        FeedID: feed.ID,
    })
    if err != nil {
        return fmt.Errorf("Error creating follow record: %v", err)
    }
    
    return nil
}

func handlerFeeds(s *state, cmd command) error {
    ctx := context.Background()

    feeds, err := s.DB.GetFeeds(ctx)
    if err != nil {
        return err
    }

    cache := make(map[uuid.UUID]string)
    for _, feed := range feeds {
        username, ok := cache[feed.UserID]
        if !ok {
            user, err := s.DB.GetUserById(ctx, feed.UserID)
            if err != nil {
                return err
            }
            username = user.Name
            cache[feed.UserID] = username
        }
        
        fmt.Printf("Name: %s, URL: %s, User: %s\n",
            feed.Name, feed.Url, username)
    }
    return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
    if len(cmd.Args) < 1 {
        return fmt.Errorf("Command follow requires a url argument")
    }
    url := cmd.Args[0]
    ctx := context.Background()
    feed, err := s.DB.GetFeedByURL(ctx, url)
    if err != nil {
        return fmt.Errorf("Error retrieving feed info from DB: %v", err)
    }

    id := uuid.New()
    created_at := time.Now()
    updated_at := created_at

    feed_follow, err := s.DB.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
        ID: id,
        CreatedAt: created_at,
        UpdatedAt: updated_at,
        UserID: user.ID,
        FeedID: feed.ID,
    })
    if err != nil {
        return fmt.Errorf("Error creating follow record: %v", err)
    }
    
    fmt.Printf("User %s is now following feed: %s\n",
        feed_follow.UserName, feed_follow.FeedName)
    return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
    ctx := context.Background()
    feed_follows, err := s.DB.GetFeedFollowsForUser(ctx, user.ID)
    if err != nil {
        return fmt.Errorf("Error retrieving user's following list: %v", err)
    }

    if len(feed_follows) > 0 {
        fmt.Printf("User %s is following:\n", user.Name)
    } else {
        fmt.Printf("User %s is not following any feeds\n", user.Name)
    }
    for _, ff := range feed_follows {
        fmt.Printf("* %s\n", ff.FeedName) 
    }
    return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
    if len(cmd.Args) < 1 {
        return fmt.Errorf("Command unfollow requires a url argument")
    }
    url := cmd.Args[0]
    ctx := context.Background()
    feed, err := s.DB.GetFeedByURL(ctx, url)
    if err != nil {
        return fmt.Errorf("Error retrieving feed info from DB: %v", err)
    }

    err = s.DB.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{
        UserID: user.ID,
        FeedID: feed.ID,
    })
    if err != nil {
        return fmt.Errorf("Error unfollowing feed: %v", err)
    }
    fmt.Printf("User %s is no longer following %s\n", user.Name, feed.Name)
    return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
    limit := 2
    if len(cmd.Args) >= 1 {
        customLimit, err := strconv.Atoi(cmd.Args[0])
        if err != nil || limit < 1 {
            return fmt.Errorf("Invalid limit provided: %v", err)
        } else {
            limit = customLimit
        }
    }

    ctx := context.Background()
    posts, err := s.DB.GetPostsForUser(ctx, database.GetPostsForUserParams{
        UserID: user.ID,
        Limit:  int32(limit),
    })
    if err != nil {
        return fmt.Errorf("Error retrieving posts: %v", err)
    }
    
    fmt.Println("***************************************")
    fmt.Printf("Found %v posts:\n", len(posts))
    fmt.Println("***************************************")
    for _, post := range posts {
        fmt.Println(post.FeedName)
        fmt.Printf("%s\n\n", post.PublishedAt.Time.Format("Mon Jan 2"))
        fmt.Printf("* %s *\n\n", post.Title)
        fmt.Printf(" --- %s\n\n", post.Description.String)
        fmt.Printf("Retrieved From: %s\n", post.Url)
        fmt.Println("***************************************")
    }
    return nil
}

