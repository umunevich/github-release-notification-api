package main

import (
	"log"

	"github.com/umunevich/github-release-notification-api/config"
	"github.com/umunevich/github-release-notification-api/internal/app"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("config error: %s", err)
	}

	app.Run(cfg)
}
