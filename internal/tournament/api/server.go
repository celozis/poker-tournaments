package tournamentgrpc

import (
	"context"
	"errors"

	pb "example.com/tournaments/internal/pb/tournament/v1"
	service "example.com/tournaments/internal/tournament/services"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	pb.UnimplementedTournamentServiceServer
	tournamentService *service.TournamentService
}

// передаем на сервер указатель на сервис турниров
func New(existingService *service.TournamentService) *Server {
	return &Server{tournamentService: existingService}
}

// вызывается первым, с сервера
func (server *Server) CreateTournament(ctx context.Context, request *pb.CreateTournamentRequest) (*pb.Created, error) {

	if request.GetStartsAt() == nil || request.StartsAt.CheckValid() != nil {
		return nil, status.Error(codes.InvalidArgument, "инвалидное начало турнира")
	}

	clubID := int(request.ClubId)
	capacity := int(request.Capacity)
	startsAt := request.StartsAt.AsTime()

	tournamentID, err := server.tournamentService.CreateTournament(
		ctx, clubID, capacity, startsAt,
	)

	if errors.Is(err, service.ErrInvalid) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err != nil {
		if ctx.Err() != nil {
			return nil, status.FromContextError(ctx.Err()).Err()
		}
		return nil, status.Error(codes.Internal, "не получилось создать турнир")
	}

	return &pb.Created{Id: int32(tournamentID)}, nil
}

func toCard(t *service.Tournament) *pb.TournamentCard {
	return &pb.TournamentCard{
		Id:        int32(t.ID),
		ClubId:    int32(t.ClubID),
		StartsAt:  timestamppb.New(t.StartsAt),
		Capacity:  int32(t.Capacity),
		SpotsLeft: int32(t.SpotsLeft()),
		Status:    t.Status,
	}
}

func (server *Server) GetTournament(ctx context.Context, request *pb.GetTournamentRequest) (*pb.TournamentCard, error) {

	tournament, err := server.tournamentService.Get(
		ctx, int(request.GetId()),
	)

	if errors.Is(err, service.ErrInvalid) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if errors.Is(err, service.ErrNotFound) {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	if err != nil {
		return nil, err
	}

	return toCard(tournament), nil
}

func (server *Server) ListTournaments(ctx context.Context, request *pb.ListTournamentsRequest) (*pb.TournamentList, error) {

	list, err := server.tournamentService.List(ctx, int(request.GetClubId()))

	if errors.Is(err, service.ErrInvalid) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err != nil {
		return nil, err
	}

	result := &pb.TournamentList{}

	for i := range list {
		result.Items = append(result.Items, toCard(&list[i]))
	}

	return result, nil
}

func (server *Server) Register(ctx context.Context, request *pb.PlayerRequest) (*emptypb.Empty, error) {
	err := server.tournamentService.Register(ctx, int(request.GetId()), int(request.GetPlayerId()))

	if errors.Is(err, service.ErrFull) {
		return nil, status.Error(codes.AlreadyExists, err.Error())
	}

	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (server *Server) Unregister(ctx context.Context, request *pb.PlayerRequest) (*emptypb.Empty, error) {
	err := server.tournamentService.Unregister(ctx, int(request.GetId()), int(request.GetPlayerId()))
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (server *Server) Knockout(ctx context.Context, request *pb.PlayerRequest) (*pb.KnockoutResult, error) {
	place, finished, err := server.tournamentService.Knockout(ctx, int(request.GetId()), int(request.GetPlayerId()))
	if err != nil {
		return nil, err
	}

	return &pb.KnockoutResult{Place: int32(place), Finished: finished}, nil
}
