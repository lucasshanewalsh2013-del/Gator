package main

import (
	"errors"
	"fmt"
	"context"
	"time"	
	"github.com/google/uuid"
	"github.com/Lucaswalsh11/gator/internal/database"
	"log"
    "database/sql"
    "strings"
	"strconv"
)

// handler helpers
func scrapeFeeds(s *state) {
	fmt.Println("we scraping boys")
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
   		fmt.Printf("couldnt get the feed bozo")
    	return
	}
fmt.Printf("fetching feed: %s\n", feed.Url)
 	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
    if err != nil {
    	fmt.Printf("cant mark the feed fetched bozo")
		return
    }
	fetchedFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
    	fmt.Println("cant fetch feed bozo.", err)
    	return
	}
	for _, item := range fetchedFeed.Channel.Item {
		fmt.Printf("found item: %s\n", item.Title)
		// parse FIRST
    publishedAt := sql.NullTime{}
    if t, err := time.Parse(time.RFC1123Z, item.PubDate); err == nil {
        publishedAt = sql.NullTime{Time: t, Valid: true}
    }

    // THEN create post
    _, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
        ID:        uuid.New(),
        CreatedAt: time.Now().UTC(),
        UpdatedAt: time.Now().UTC(),
        Title:     item.Title,
        Url:       item.Link,
        Description: sql.NullString{
            String: item.Description,
            Valid:  true,
        },
        PublishedAt: publishedAt,
        FeedID:    feed.ID,
    })
    if err != nil {
    if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
        continue
    }
    log.Printf("Couldn't create post: %v", err)
    continue
}
}
	return
}

// handlers
func handlerLogin(s *state, cmd command) error {
    if len(cmd.args) == 0 {
        return errors.New("no username was passed bozo")
    }
    _, err := s.db.GetUser(context.Background(), cmd.args[0])
    if err != nil {
        log.Fatal(err)
    }
	err = s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Println("user set bozo")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("no username was passed bozo")
	}
	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
    ID:        uuid.New(),
    CreatedAt: time.Now(),
    UpdatedAt: time.Now(),
    Name:      cmd.args[0],
})
	if err != nil {
		log.Fatal(err)
	}
	err = s.cfg.SetUser(user.Name)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("good job bozo")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
			continue
		}
		fmt.Printf("* %s\n", user.Name)
	}
	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
        return fmt.Errorf("arguments are wrong bozo")
    }
	timeBetweenReqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Collecting feeds every %v\n", timeBetweenReqs)
	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
    	scrapeFeeds(s)
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 2 {
        return fmt.Errorf("arguments are wrong bozo")
    }
    name := cmd.args[0]
    url := cmd.args[1]

    feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
        ID:        uuid.New(),
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
        Name:      name,
        Url:       url,
        UserID:    user.ID,
    })
    if err != nil {
        return err
    }

    _, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
        ID:        uuid.New(),
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
        UserID:    user.ID,
        FeedID:    feed.ID,
    })
    if err != nil {
        return fmt.Errorf("cant find the auto-follow feed bozo")
    }

    fmt.Println(feed)
    return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		user, err := s.db.GetUserById(context.Background(), feed.UserID)
		if err != nil {
			return err
		}
		fmt.Println(user.Name)
		fmt.Println(feed.Name)
		fmt.Println(feed.Url)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
    if len(cmd.args) != 1 {
        return fmt.Errorf("ur trash bozo")
    }
    url := cmd.args[0]

    feed, err := s.db.GetFeedByURL(context.Background(), url)
    if err != nil {
        return fmt.Errorf("couldnt find ur feed bozo")
    }
    ffRow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
   	 	ID:        uuid.New(),
    	CreatedAt: time.Now(),
    	UpdatedAt: time.Now(),
    	UserID:    user.ID,
    	FeedID:    feed.ID,
	})
    if err != nil {
        return fmt.Errorf("couldn't follow the feed bozo")
    }

    fmt.Printf("%s -> %s\n", ffRow.UserName, ffRow.FeedName)
    return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
    follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
    if err != nil {
        return fmt.Errorf("cant get who ur following bozo")
    }
    for _, ff := range follows {
        fmt.Println(ff.FeedName)
    }
    return nil
}

func handlerUnFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
        return fmt.Errorf("ur trash bozo")
    }
    url := cmd.args[0]

    feed, err := s.db.GetFeedByURL(context.Background(), url)
    if err != nil {
        return fmt.Errorf("couldnt find ur feed bozo")
    }
	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
    	UserID: user.ID,
    	FeedID: feed.ID,
	})
	if err != nil {
        return fmt.Errorf("couldn't follow the feed bozo")
    }
    return nil
}

func handlerBrowse(s *state, cmd command) error {
	limit := 2
	if len(cmd.args) == 1 {
   		var err error
    	limit, err = strconv.Atoi(cmd.args[0])
    	if err != nil {
       		return fmt.Errorf("invalid limit: %w", err)
    	}
	}
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
    	return fmt.Errorf("couldn't get user: %w", err)
	}
	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
	    UserID: user.ID,
	    Limit:  int32(limit),
	})
	if err != nil {
  		return fmt.Errorf("couldn't get posts: %w", err)
	}
	for _, post := range posts {
    	fmt.Printf("%s\n%s\n\n", post.Title, post.Url)
	}
	return nil
}