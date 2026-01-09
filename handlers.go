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

func handler_aggregate(s *state, cmd command) error {
	const furl = "https://www.wagslane.dev/index.xml"
	rss, err := fetchFeed(context.Background(), furl)
	if err != nil {
		return err
	}
	fmt.Println(*rss)

	return nil
}

func handler_addfeed(s *state, cmd command) error {
	if len(cmd.params) < 2 {
		return fmt.Errorf("addfeed needs a name string then a url string")
	}
	url := cmd.params[1]
	name := cmd.params[0]
	if strings.Contains(name, ".") && !strings.Contains(url, ".") {
		url = cmd.params[0]
		name = cmd.params[1]
	}
	id, err := s.db.GetsIDbyName(context.Background(), s.cfg.Current_user_name)
	if err != nil {
		return fmt.Errorf("failed to fetch current users id: %s", err)
	}

	feed_entry, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:     uuid.New(),
		Name:   name,
		Url:    url,
		UserID: id,
	})
	if err != nil {
		return fmt.Errorf("failed to add feed to db ;-; :: %s", err)
	}

	feed, err := fetchFeed(context.Background(), feed_entry.Url)
	if err != nil {
		return fmt.Errorf("failed to add fetch ;-;")
	}
	fmt.Println(feed.Channel)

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

func handler_follow(s *state, cmd command) error {
	return nil
}
