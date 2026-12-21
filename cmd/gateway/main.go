package main

import (
    "log"

    "example.com/tournaments/config"
    "example.com/tournaments/internal/gateway/bootstrap"
)

func main() {
    cfg := config.LoadGateway()

    if err := bootstrap.Run(cfg); err != nil {
        log.Fatal(err)
    }
}