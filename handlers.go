package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/cosmopolitics/rss_aggregator/internal/database"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

func handler_login(s *state, cmd command) error {
	if len(cmd.params) < 1 {
		return fmt.Errorf("login expects a username")
	}

	names, err := s.db.GetNames(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get names: %s", err)
	}

	found := slices.Contains(names, cmd.params[0])
	if !found {
		return fmt.Errorf("User not found")
	}

	s.cfg.SetUser(cmd.params[0])
	fmt.Printf("username successfully set to %s\n", cmd.params[0])

	return nil
}

func handler_register(s *state, cmd command) error {
	if len(cmd.params) < 1 {
		return fmt.Errorf("no one to register...")
	}

	names, err := s.db.GetNames(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get names: %s", err)
	}

	found := slices.Contains(names, cmd.params[0])
	if found {
		return fmt.Errorf("Someone has layed their claim to this name before you ;-;")
	}

	u, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.params[0],
	})
	if err != nil {
		return fmt.Errorf("failed to create user in db: %s", err)
	}
	err = s.cfg.SetUser(u.Name)
	if err != nil {
		return fmt.Errorf("failed to login user after creation: %s", err)
	}

	fmt.Printf("user %s created\n", u.Name)
	// fmt.Println(u)

	return nil
}

func handler_reset(s *state, cmd command) error {
	err := s.db.FullDBReset(context.Background())
	if err != nil {
		return fmt.Errorf("failed reset: %s", err)
	}

	return nil
}

func handler_users(s *state, cmd command) error {
	names, err := s.db.GetNames(context.Background())
	if err != nil {
		return err
	}

	for _, name := range names {
		if name == s.cfg.Current_user_name {
			fmt.Println(name + " (current)")
			continue
		}
		fmt.Println(name)
	}
	return nil
}

func handler_aggregate(s *state, cmd command, user database.User) error {
	if len(cmd.params) != 1 {
		return fmt.Errorf("Usage: agg <time_between_pings>")
	}
	downtime, err := time.ParseDuration(cmd.params[0])
	if err != nil {
		return err
	}
	ticker := time.NewTicker(downtime)
	fmt.Printf("Collecting feeds every %s\n", downtime)
	for ; ; <-ticker.C {
		following_list, err := s.db.GetFollowingByUserName(context.Background(), user.Name)
		if err != nil {
			return err
		}
		for _, ff_entry := range following_list {
			feed, err := s.db.GetFeedById(context.Background(), ff_entry.FeedID)
			if err != nil {
				return nil
			}
			rss, err := fetchFeed(context.Background(), feed.Url)
			if err != nil {
				return fmt.Errorf("failed to fetch feed: %s", err)
			}
			err = s.db.MarkUpdated(context.Background(), feed.ID)
			if err != nil {
				return fmt.Errorf("failed to mark updated: %s", err)
			}

			fmt.Printf("\nChannel Title: %s\n", rss.Channel.Title)
			for _, item := range rss.Channel.Item {
				fmt.Printf("| %s\n", item.Title)
			}
		}
	}
}

func handler_addfeed(s *state, cmd command, user database.User) error {
	if len(cmd.params) < 2 {
		return fmt.Errorf("addfeed needs a name string then a url string")
	}
	url := cmd.params[1]
	name := cmd.params[0]
	if strings.Contains(name, ".") && !strings.Contains(url, ".") {
		url = cmd.params[0]
		name = cmd.params[1]
	}

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:     uuid.New(),
		Name:   name,
		Url:    url,
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to add feed to db ;-; :: %s", err)
	}

	_, err = s.db.AddToFollowingTable(context.Background(),
		database.AddToFollowingTableParams{
			ID:        uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			UserID:    user.ID,
			FeedID:    feed.ID,
		})
	if err != nil {
		return fmt.Errorf("couldn't create feed follow: %w", err)
	}

	feed_post, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("failed to add fetch ;-;")
	}
	fmt.Println(feed_post.Channel)

	return nil
}

func handler_feeds(s *state, cmd command) error {
	data, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, d := range data {
		fmt.Println(d.FeedName)
		fmt.Println(d.Url)
		fmt.Println(d.UserName.String)
	}

	return nil
}

func printFeedFollow(username, feedname string) {
	fmt.Printf("* User:          %s\n", username)
	fmt.Printf("* Feed:          %s\n", feedname)
}

func handler_follow(s *state, cmd command, user database.User) error {
	if len(cmd.params) != 1 {
		return fmt.Errorf("usage: %s <feed_url>", cmd.name)
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.params[0])
	if err != nil {
		return fmt.Errorf("couldn't get feed: %w", err)
	}

	ffRow, err := s.db.AddToFollowingTable(context.Background(),
		database.AddToFollowingTableParams{
			ID:        uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			UserID:    user.ID,
			FeedID:    feed.ID,
		})
	if err != nil {
		return fmt.Errorf("couldn't create feed follow: %w", err)
	}

	fmt.Println("Feed follow created:")
	printFeedFollow(ffRow.UserName, ffRow.FeedName)
	return nil
}

func handler_following(s *state, cmd command, user database.User) error {
	feeds, err := s.db.GetFollowingByUserName(context.Background(), user.Name)
	if err != nil {
		return nil
	}
	for _, f := range feeds {
		fmt.Println(f.FeedName)
	}

	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.Current_user_name)
		if err != nil {
			return err
		}
		err = handler(s, cmd, user)
		if err != nil {
			return err
		}

		return nil
	}
}

func handler_unfollow(s *state, cmd command, user database.User) error {
	if len(cmd.params) > 1 {
		return fmt.Errorf("too many paramaters, usage: unfollow \"<feed url>\"")
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.params[0])
	if err != nil {
		return fmt.Errorf("failed to index feed by url: %s", err)
	}

	err = s.db.Unfollow(context.Background(),
		database.UnfollowParams{
			FeedID: feed.ID,
			UserID: user.ID,
		})
	if err != nil {
		return fmt.Errorf("failed to unfollow: %s", err)
	}

	return nil
}
