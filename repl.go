package main

import (
	"fmt"
	"os"

	"github.com/cosmopolitics/rss_aggregator/internal/config"
)

type state struct {
	cfg *config.Config
}

type command struct {
	name   string
	params []string
}

type commands struct {
	cmds map[string]func(s *state, cmd command) error
}

func (c *commands) run(s *state, cmd command) error {
	err := c.cmds[cmd.name](s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(s *state, cmd command) error) {
	c.cmds[name] = f
}

func handler_login(s *state, cmd command) error {
	if len(cmd.params) < 1 {
		fmt.Println("login expects a username")
		os.Exit(1)
	}
	s.cfg.SetUser(cmd.params[0])
	fmt.Printf("username successfully set to %s", cmd.params[0])

	return nil
}
