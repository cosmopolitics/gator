package main

import (
	"fmt"

	"github.com/cosmopolitics/rss_aggregator/internal/config"
	"github.com/cosmopolitics/rss_aggregator/internal/database"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

type command struct {
	name   string
	params []string
}

type commands struct {
	cmds map[string]func(s *state, cmd command) error
}

func (c *commands) run(s *state, cmd command) error {
	if _, exists := c.cmds[cmd.name]; exists {
		err := c.cmds[cmd.name](s, cmd)
		if err != nil {
			return err
		}
	} else {
		return fmt.Errorf("Command doesnt exist")
	}
	return nil
}

func (c *commands) register(name string, f func(s *state, cmd command) error) {
	c.cmds[name] = f
}

