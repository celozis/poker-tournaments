package main

import (
	"context"
	"log"

	"example.com/tournaments/config"
	"example.com/tournaments/internal/tournament/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	if err := bootstrap.Run(context.Background(), cfg); err != nil {
		log.Fatal(err)
	}
}
