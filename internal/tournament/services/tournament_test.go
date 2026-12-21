package service_test

import (
	"context"
	"testing"
	"time"

	service "example.com/tournaments/internal/tournament/services"
	"example.com/tournaments/internal/tournament/storage"
	"github.com/stretchr/testify/require"
)

func TestKnockoutDeterminesWinner(t *testing.T) {
	ctx := context.Background()
	s := service.New(storage.NewMemory())
	// В UTC ещё 31 декабря, а в Екатеринбурге уже 1 января.
	start := time.Date(2026, 12, 31, 19, 0, 0, 0, time.UTC)
	id, err := s.CreateTournament(ctx, 1, 4, start)
	require.NoError(t, err)

	require.NoError(t, s.Register(ctx, id, 7))
	_, _, err = s.Knockout(ctx, id, 7)
	require.Error(t, err)

	require.NoError(t, s.Register(ctx, id, 9))
	require.NoError(t, s.Register(ctx, id, 10))

	place, finished, err := s.Knockout(ctx, id, 9)
	require.NoError(t, err)
	require.Equal(t, 3, place)
	require.False(t, finished)

	_, _, err = s.Knockout(ctx, id, 9)
	require.Error(t, err)

	place, finished, err = s.Knockout(ctx, id, 7)
	require.NoError(t, err)
	require.Equal(t, 2, place)
	require.True(t, finished)

	tr, err := s.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, service.Finished, tr.Status)
	require.Equal(t, map[int]int{10: 1, 7: 2, 9: 3}, tr.Places)

	event, err := tr.BuildFinishedEvent()
	require.NoError(t, err)
	require.Equal(t, 2027, event.Season)
	require.Len(t, event.Results, 3)
	require.Equal(t, 10, event.Results[0].PlayerID)
	require.Equal(t, 1, event.Results[0].Place)
}
