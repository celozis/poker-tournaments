package ratinggrpc

import (
	"context"

	pb "example.com/tournaments/internal/pb/rating/v1"
	service "example.com/tournaments/internal/rating/services"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"log"
	"time"

	tourpb "example.com/tournaments/internal/pb/tournament/v1"
)

type Server struct {
	pb.UnimplementedRatingServiceServer
	ratingService    *service.RatingService
	tournamentClient tourpb.TournamentServiceClient
}

// создать указатель на сервис рейтинга
func New(existingService *service.RatingService, client tourpb.TournamentServiceClient) *Server {
	return &Server{ratingService: existingService, tournamentClient: client}
}

// принимает контекст и запрос, проверяет id клуба и вызывает getRating для одного клуба
func (server *Server) GetClubRating(ctx context.Context, request *pb.GetClubRatingRequest) (*pb.ClubRating, error) {
	if request.GetClubId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "ID клуба должен быть больше нуля")
	}

	return server.getRating(ctx, int(request.ClubId), int(request.Season))
}

// вызывает getRating по всей лиге
func (server *Server) GetLeagueRating(ctx context.Context, request *pb.GetLeagueRatingRequest) (*pb.ClubRating, error) {
	return server.getRating(ctx, 0, int(request.GetSeason()))
}

// получить рейтинг (топ)
func (server *Server) getRating(ctx context.Context, clubID, season int) (*pb.ClubRating, error) {
	if season <= 0 {
		return nil, status.Error(codes.InvalidArgument, "укажи сезон больше нуля")
	}

	rows, err := server.ratingService.Top(ctx, clubID, season)
	if err != nil {
		return nil, status.Error(codes.Internal, "не удалось получить рейтинг")
	}

	answer := &pb.ClubRating{}

	for _, row := range rows {
		answer.Items = append(answer.Items, &pb.RatingRow{PlayerId: int32(row.PlayerID), Points: int32(row.Points)})
	}

	return answer, nil
}

// получить рейтинг клуба, зная только id турнира (рейтинг напрямую обращается к  турнирам)
func (server *Server) GetClubRatingByTournament(ctx context.Context, request *pb.TournamentRatingRequest) (*pb.ClubRating, error) {
	id := request.GetTournamentId()
	if id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "ID турнира должен быть больше нуля")
	}

	callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	card, err := server.tournamentClient.GetTournament(callCtx, &tourpb.GetTournamentRequest{Id: id})
	log.Println("GetTournament", id, status.Code(err))
	if err != nil {
		return nil, err
	}

	if card.GetClubId() <= 0 || card.GetStartsAt().CheckValid() != nil {
		return nil, status.Error(codes.Internal, "турнир вернул неверные данные")
	}

	season := card.StartsAt.AsTime().In(time.FixedZone("UTC+5", 5*3600)).Year()
	return server.getRating(ctx, int(card.ClubId), season)
}
