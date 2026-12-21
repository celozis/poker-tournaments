package config

import (
	"errors"
	"net"
	"os"
	"strconv"
)

type Tournament struct {
	GRPCAddr    string
	DatabaseURL string
}

func LoadConfig() (Tournament, error) {
	addr, ok := os.LookupEnv("GRPC_ADDR")
	if !ok {
		addr = ":50051"
	}

	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return Tournament{}, errors.New("нужен адрес с портом")
	}

	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return Tournament{}, errors.New("неверный порт")
	}

	return Tournament{GRPCAddr: addr, DatabaseURL: os.Getenv("DATABASE_URL")}, nil
}

type Gateway struct {
	HTTPAddr       string
	TournamentAddr string
	RatingAddr     string
}

func LoadGateway() Gateway {
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	tournamentAddr := os.Getenv("TOURNAMENT_ADDR")
	if tournamentAddr == "" {
		tournamentAddr = "127.0.0.1:50051"
	}

	ratingAddr := os.Getenv("RATING_ADDR")
	if ratingAddr == "" {
		ratingAddr = "127.0.0.1:50052"
	}
	return Gateway{HTTPAddr: httpAddr, TournamentAddr: tournamentAddr, RatingAddr: ratingAddr}
}

type Rating struct {
	GRPCAddr       string
	DatabaseURL    string
	TournamentAddr string
}

func LoadRating() (Rating, error) {
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = ":50052"
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return Rating{}, errors.New("для Rating нужен DATABASE_URL")
	}

	tournamentAddr := os.Getenv("TOURNAMENT_ADDR")
	if tournamentAddr == "" {
		tournamentAddr = "127.0.0.1:50051"
	}
	return Rating{GRPCAddr: addr, DatabaseURL: url, TournamentAddr: tournamentAddr}, nil
}
