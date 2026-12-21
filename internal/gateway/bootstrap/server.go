package bootstrap

import (
	"context"
	"log"
	"net/http"

	"example.com/tournaments/config"
	pb "example.com/tournaments/internal/pb/tournament/v1"

	ratingpb "example.com/tournaments/internal/pb/rating/v1"
	"example.com/tournaments/internal/pb/swagger"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Run(cfg config.Gateway) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jsonConverter := &runtime.JSONPb{UseProtoNames: true, EmitUnpopulated: true}
	router := runtime.NewServeMux(runtime.WithMarshalerOption(runtime.MIMEWildcard, jsonConverter))

	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err := pb.RegisterTournamentServiceHandlerFromEndpoint(ctx, router, cfg.TournamentAddr, opts)
	if err != nil {
		return err
	}

	err = ratingpb.RegisterRatingServiceHandlerFromEndpoint(ctx, router, cfg.RatingAddr, opts)
	if err != nil {
		return err
	}

	log.Println("HTTP:", cfg.HTTPAddr, "Tournament:", cfg.TournamentAddr, "Rating:", cfg.RatingAddr)

	routes := buildRoutes(router)
	return http.ListenAndServe(cfg.HTTPAddr, routes)
}

func buildRoutes(router http.Handler) http.Handler {
	routes := http.NewServeMux()

	routes.HandleFunc("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(swagger.Spec)
	})

	routes.Handle("/docs/", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	routes.Handle("/", router)

	return routes
}
