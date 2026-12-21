package service_test

import (
	"context"
	"testing"
	"time"

	service "example.com/tournaments/internal/tournament/services"
	"example.com/tournaments/internal/tournament/storage"
	"github.com/stretchr/testify/require"
)

func TestRegistration(t *testing.T) {
	ctx := context.Background()
	s := service.New(storage.NewMemory())

	id, err := s.CreateTournament(ctx, 1, 2, time.Now())
	require.NoError(t, err)
	require.NoError(t, s.Register(ctx, id, 7))
	require.Error(t, s.Register(ctx, id, 7))
	require.NoError(t, s.Register(ctx, id, 9))
	require.ErrorIs(t, s.Register(ctx, id, 10), service.ErrFull)

	require.NoError(t, s.Unregister(ctx, id, 9))
	require.NoError(t, s.Register(ctx, id, 10))

	tr, err := s.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, map[int]int{7: 0, 10: 0}, tr.Scores)
	require.Zero(t, tr.SpotsLeft())
}

func TestListTournamentsByClub(t *testing.T) {
	ctx := context.Background()
	s := service.New(storage.NewMemory())
	startsAt := time.Now()

	_, err := s.CreateTournament(ctx, 1, 0, startsAt)
	require.ErrorIs(t, err, service.ErrInvalid)

	first, err := s.CreateTournament(ctx, 1, 4, startsAt)
	require.NoError(t, err)
	_, err = s.CreateTournament(ctx, 2, 4, startsAt)
	require.NoError(t, err)
	last, err := s.CreateTournament(ctx, 1, 4, startsAt)
	require.NoError(t, err)

	list, err := s.List(ctx, 1)
	require.NoError(t, err)
	require.Len(t, list, 2)
	require.Equal(t, first, list[0].ID)
	require.Equal(t, last, list[1].ID)
}
