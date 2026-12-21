package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"
)

var ErrInvalid = errors.New("неверные данные 😮")
var ErrNotFound = errors.New("турнир не найден 😔")

// чтобы быть хранилищем, нужно иметь эти функции
type TournamentStorage interface {
	SaveTournament(ctx context.Context, tr *Tournament) (int, error)
	Get(ctx context.Context, id int) (*Tournament, error)
	List(ctx context.Context, clubID int) ([]Tournament, error)
	Update(ctx context.Context, id int, change func(*Tournament) error) error
}

// сервис управления хранилищем туринра
type TournamentService struct {
	tournaments TournamentStorage
}

// создать сервис с выбраным хранилищем
func New(store TournamentStorage) *TournamentService {
	return &TournamentService{tournaments: store}
}

// создать турнир и сохранить в хранилище
func (s *TournamentService) CreateTournament(ctx context.Context, clubID, capacity int, startsAt time.Time) (int, error) {

	if clubID <= 0 {
		return 0, fmt.Errorf("%w: ID клуба должен быть больше нуля", ErrInvalid)
	}

	if startsAt.IsZero() {
		return 0, fmt.Errorf("%w: нет времени старта турнира", ErrInvalid)
	}

	tournament, err := NewTournament(clubID, capacity, startsAt)
	if err != nil {
		return 0, err
	}

	return s.tournaments.SaveTournament(ctx, tournament)
}

func (s *TournamentService) Get(ctx context.Context, id int) (*Tournament, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: ID турнира должен быть больше нуля", ErrInvalid)
	}

	return s.tournaments.Get(ctx, id)
}

func (s *TournamentService) List(ctx context.Context, clubID int) ([]Tournament, error) {
	if clubID <= 0 {
		return nil, fmt.Errorf("%w: ID клуба должен быть больше нуля", ErrInvalid)
	}

	list, err := s.tournaments.List(ctx, clubID)
	if err != nil {
		return nil, err
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].ID < list[j].ID
	})

	return list, nil
}

func (s *TournamentService) Register(ctx context.Context, id, playerID int) error {
	if id <= 0 {
		return fmt.Errorf("%w: ID турнира должен быть больше нуля", ErrInvalid)
	}

	change := func(t *Tournament) error {
		return t.Register(playerID)
	}

	return s.tournaments.Update(ctx, id, change)
}

func (s *TournamentService) Unregister(ctx context.Context, id, playerID int) error {
	if id <= 0 {
		return fmt.Errorf("%w: ID турнира должен быть больше нуля", ErrInvalid)
	}

	change := func(t *Tournament) error {
		return t.Unregister(playerID)
	}

	return s.tournaments.Update(ctx, id, change)
}

func (s *TournamentService) Knockout(ctx context.Context, id, playerID int) (int, bool, error) {
	if id <= 0 {
		return 0, false, fmt.Errorf("%w: ID турнира должен быть больше нуля", ErrInvalid)
	}

	var place int
	var finished bool

	change := func(t *Tournament) error {
		var err error
		place, finished, err = t.Knockout(playerID)
		return err
	}

	err := s.tournaments.Update(ctx, id, change)
	if err != nil {
		return 0, false, err
	}

	return place, finished, nil
}
