package main

import (
	"fmt"

	"github.com/cosmopolitics/rss_aggregator/internal/config"
)

func main() {
	cfg := config.Config{}
	err := config.Read(&cfg)
	if err != nil {
		fmt.Println(err)
	}
	cfg.SetUser("cosmo")

	fmt.Println(cfg)
}
