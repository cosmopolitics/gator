package main

import (
	"context"
	"fmt"
	"time"

	"github.com/cosmopolitics/rss_aggregator/internal/database"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

func printFeedFollow(username, feedname string) {
	fmt.Printf("* User:          %s\n", username)
	fmt.Printf("* Feed:          %s\n", feedname)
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

func scrapeFeed(s *state, user database.User) error {
	following_list, err := s.db.GetFollowingByUserName(context.Background(), user.Name)
	if err != nil {
		return fmt.Errorf("failed to get following list by username: %s", err)
	}
	for _, ff_entry := range following_list {
		feed, err := s.db.GetFeedById(context.Background(), ff_entry.FeedID)
		if err != nil {
			return fmt.Errorf("failed to index feed by id: %s", err)
		}
		rss, err := fetchFeed(context.Background(), feed.Url)
		if err != nil {
			return fmt.Errorf("failed to fetch feed: %s", err)
		}
		err = s.db.MarkUpdated(context.Background(), feed.ID)
		if err != nil {
			return fmt.Errorf("failed to mark updated: %s", err)
		}
		for _, item := range rss.Channel.Item {
			pubdate, err := time.Parse(time.RFC1123Z, item.PubDate)
			if err != nil {
				return fmt.Errorf("failed to parse time: %s", err)
			}

			fmt.Println(item.Title)
			err = s.db.CreatePost(context.Background(),
				database.CreatePostParams{
					ID:          uuid.New(),
					FeedID:      feed.ID,
					Url:         item.Link,
					Title:       item.Title,
					Description: item.Description,
					PublishedAt: pubdate,
				})
			if err != nil {
				return fmt.Errorf("failed to create post: %s", err)
			}
		}
	}
	return nil
}
