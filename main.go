package main

import (
	"fmt"
	"os"

	"github.com/cosmopolitics/rss_aggregator/internal/config"
)

func main() {
	s := &state{&config.Config{}}
	err := config.Read(s.cfg)
	if err != nil {
		fmt.Println(err)
	}

	if len(os.Args) < 2 {
		fmt.Println("Error: no command supplied")
		os.Exit(1)
	}

	cmds := commands{
		cmds: map[string]func(s *state, cmd command) error{
			"login": handler_login,
		},
	}
	cmds.run(s, command{os.Args[1], os.Args[2:]})

	os.Exit(0)
}
