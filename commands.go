package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/aleksaelezovic/rss-gator/internal/config"
	"github.com/aleksaelezovic/rss-gator/internal/database"

	"github.com/google/uuid"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("error getting user from database: %w", err)
		}
		return handler(s, cmd, user)
	}
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) != 0 {
		newLimit, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("error parsing limit: %w", err)
		}
		limit = newLimit
	}
	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("error getting posts for user: %w", err)
	}
	for _, post := range posts {
		fmt.Printf("- %s\n", post.Title)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("missing feed URL")
	}
	feed, err := s.db.GetFeed(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("error getting feed from database: %w", err)
	}
	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error deleting feed follow: %w", err)
	}
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("error getting feed follows for user: %w", err)
	}
	for _, follow := range follows {
		fmt.Printf("* %s (%s) [%s]\n", follow.FeedName, follow.FeedUrl, follow.UserName)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("missing feed URL")
	}
	feed, err := s.db.GetFeed(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("error getting feed from database: %w", err)
	}
	follow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow: %w", err)
	}
	log.Printf("%+v\n", follow)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error getting feeds: %w", err)
	}
	for _, feed := range feeds {
		fmt.Printf("* %s (%s) [%s]\n", feed.Name, feed.Url, feed.UserName)
	}
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("missing feed name and URL")
	}
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed: %w", err)
	}
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow: %w", err)
	}
	log.Printf("%+v\n", feed)
	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("missing duration (time between requests)")
	}
	d, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("error parsing duration: %w", err)
	}
	fmt.Printf("Collecting feeds every %v\n", d)

	t := time.NewTicker(d)
	for ; ; <-t.C {
		feed, err := s.db.GetNextFeedToFetch(context.Background())
		if err != nil {
			return fmt.Errorf("error getting next feed to fetch: %w", err)
		}
		_, err = s.db.MarkFeedFetched(context.Background(), feed.ID)
		if err != nil {
			return fmt.Errorf("error marking feed fetched: %w", err)
		}
		rss, err := fetchFeed(context.Background(), feed.Url)
		if err != nil {
			return fmt.Errorf("error fetching feed: %w", err)
		}
		for _, item := range rss.Channel.Item {
			publishedAt, err := time.Parse(time.RFC1123, item.PubDate)
			if err != nil {
				return fmt.Errorf("error parsing published date: %w", err)
			}
			_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
				ID:          uuid.New(),
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				Title:       item.Title,
				Url:         item.Link,
				Description: item.Description,
				PublishedAt: publishedAt,
				FeedID:      feed.ID,
			})
			if err != nil {
				if strings.Contains(err.Error(), "duplicate key") {
					continue
				}
				return fmt.Errorf("error creating post: %w", err)
			}
		}
	}
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error getting users: %w", err)
	}
	for _, user := range users {
		note := ""
		if user.Name == s.cfg.CurrentUserName {
			note = " (current)"
		}
		fmt.Printf("* %s%s\n", user.Name, note)
	}
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error deleting users: %w", err)
	}
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("missing name")
	}

	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		if !errors.Is(sql.ErrNoRows, err) {
			return fmt.Errorf("error getting user: %w", err)
		}
	} else {
		return fmt.Errorf("user with name '%s' already exists", cmd.args[0])
	}

	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      cmd.args[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("error creating user: %w", err)
	}
	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("error setting user: %w", err)
	}

	fmt.Println("User registered successfully")
	log.Printf("%+v\n", user)
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("missing username")
	}
	user, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		if errors.Is(sql.ErrNoRows, err) {
			return fmt.Errorf("user with name '%s' does not exist", cmd.args[0])
		}
		return fmt.Errorf("error getting user from database: %w", err)
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("error setting user: %w", err)
	}
	fmt.Println("User set successfully")
	return nil
}

type state struct {
	cfg *config.Config
	db  *database.Queries
}

type command struct {
	name string
	args []string
}

type commands struct {
	handlers map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.handlers[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}
	return handler(s, cmd)
}

func (c *commands) register(name string, handler func(*state, command) error) {
	c.handlers[name] = handler
}
