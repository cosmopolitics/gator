package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/cosmopolitics/rss_aggregator/internal/config"
	"github.com/cosmopolitics/rss_aggregator/internal/database"
)

func main() {
	// init state
	s := &state{
		&config.Config{},
		&database.Queries{},
	}

	err := config.Read(s.cfg)
	if err != nil {
		fmt.Println(err)
	}
	// connect
	db, err := sql.Open("postgres", s.cfg.Db_url)
	if err != nil {
		fmt.Printf("failed to connect to db: %s\n", err)
		os.Exit(1)
	}
	s.db = database.New(db)

	// command
	if len(os.Args) < 2 {
		fmt.Println("Error: no command supplied")
		os.Exit(1)
	}

	cmds := commands{
		cmds: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handler_login)
	cmds.register("register", handler_register)
	cmds.register("reset", handler_reset)
	cmds.register("users", handler_users)
	cmds.register("feeds", handler_feeds)
	cmds.register("agg", middlewareLoggedIn(handler_aggregate))
	cmds.register("addfeed", middlewareLoggedIn(handler_addfeed))
	cmds.register("follow", middlewareLoggedIn(handler_follow))
	cmds.register("following", middlewareLoggedIn(handler_following))
	cmds.register("unfollow", middlewareLoggedIn(handler_unfollow))
	cmds.register("browse", middlewareLoggedIn(handler_browse))

	err = cmds.run(s, command{os.Args[1], os.Args[2:]})
	if err != nil {
		fmt.Printf("failed to execute command: %s\n", err)
		os.Exit(1)
	}

	os.Exit(0)
}
