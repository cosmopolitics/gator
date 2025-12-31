package main

import (
	"context"
	"fmt"
	"slices"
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
	fmt.Printf("username successfully set to %s", cmd.params[0])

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

func hander_reset(s *state, cmd command) error {
	err := s.db.FullDBReset(context.Background())
	if err != nil {
		return fmt.Errorf("failed reset: %s", err)
	}

	return nil
}
