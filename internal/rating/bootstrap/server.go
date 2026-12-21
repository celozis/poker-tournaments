package bootstrap

import (
	"context"
	"log"
	"net"

	"example.com/tournaments/config"
	pb "example.com/tournaments/internal/pb/rating/v1"
	ratinggrpc "example.com/tournaments/internal/rating/api"
	service "example.com/tournaments/internal/rating/services"
	"example.com/tournaments/internal/rating/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	tourpb "example.com/tournaments/internal/pb/tournament/v1"
	"google.golang.org/grpc/credentials/insecure"

	"os"

	"example.com/tournaments/internal/rating/consumer"

	"time"

	"github.com/redis/go-redis/v9"
)

func Run(ctx context.Context, cfg config.Rating) error {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return err
	}

	store := storage.NewPostgres(pool)
	
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "127.0.0.1:6379"
	}

	cache := redis.NewClient(&redis.Options{
		Addr:          redisAddr,
		MaxRetries:    -1,
		DialerRetries: 1,
		DialTimeout:   150 * time.Millisecond,
		ReadTimeout:   150 * time.Millisecond,
		WriteTimeout:  150 * time.Millisecond,
	})
	defer cache.Close()

	ratingService := service.New(store, cache)

	addr := os.Getenv("KAFKA_ADDR")
	if addr == "" {
		addr = "127.0.0.1:9092"
	}

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go consumer.Run(workerCtx, ratingService, addr)

	conn, err := grpc.NewClient(cfg.TournamentAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	client := tourpb.NewTournamentServiceClient(conn)
	pointer := ratinggrpc.New(ratingService, client)

	listener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	pb.RegisterRatingServiceServer(grpcServer, pointer)
	log.Println("Rating gRPC:", listener.Addr())
	return grpcServer.Serve(listener)
}
