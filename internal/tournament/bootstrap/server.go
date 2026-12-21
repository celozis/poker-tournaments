package bootstrap

import (
	"context"
	"log"
	"net"

	"os"

	"example.com/tournaments/config"
	pb "example.com/tournaments/internal/pb/tournament/v1"
	tournamentgrpc "example.com/tournaments/internal/tournament/api"
	"example.com/tournaments/internal/tournament/producer"
	service "example.com/tournaments/internal/tournament/services"
	"example.com/tournaments/internal/tournament/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

func Run(ctx context.Context, cfg config.Tournament) error {
	var store service.TournamentStorage

	if cfg.DatabaseURL == "" {
		store = storage.NewMemory()
		log.Println("Хранилище: Memory")
	} else {
		pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer pool.Close()

		if err := pool.Ping(ctx); err != nil {
			return err
		}

		pg := storage.NewPostgres(pool)
		store = pg

		addr := os.Getenv("KAFKA_ADDR")
		if addr == "" {
			addr = "127.0.0.1:9092"
		}

		workerCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		go producer.Run(workerCtx, pg, addr)
		log.Println("Хранилище: PostgreSQL")
	}

	tournamentService := service.New(store)
	pointer := tournamentgrpc.New(tournamentService)

	listener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTournamentServiceServer(grpcServer, pointer)

	log.Println("gRPC:", listener.Addr())
	return grpcServer.Serve(listener)
}
