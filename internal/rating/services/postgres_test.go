package service

import (
	"context"
	"maps"
	"os"
	"testing"

	"example.com/tournaments/internal/rating/models"
	"example.com/tournaments/internal/rating/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestApplyPostgres(t *testing.T) {
	url := os.Getenv("TEST_RATING_URL")
	if url == "" {
		t.Skip("TEST_RATING_URL не задан")
	}

	ctx := context.Background()

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}

	cfg.MaxConns = 1
	cfg.ConnConfig.RuntimeParams["search_path"] = "pg_temp"

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, "CREATE TEMP TABLE points (LIKE public.points INCLUDING ALL)")
	if err != nil {
		t.Fatal(err)
	}

	_, err = pool.Exec(ctx, "CREATE TEMP TABLE processed_events (LIKE public.processed_events INCLUDING ALL)")
	if err != nil {
		t.Fatal(err)
	}

	store := storage.NewPostgres(pool)
	s := New(store, nil)

	first := models.Finished{
		EventID: "finished:1", TournamentID: 1, ClubID: 1, Season: 2027,
		Results: []models.Result{{PlayerID: 10, Place: 1}, {PlayerID: 7, Place: 2}, {PlayerID: 9, Place: 3}},
	}

	second := models.Finished{
		EventID: "finished:2", TournamentID: 2, ClubID: 2, Season: 2027,
		Results: []models.Result{{PlayerID: 9, Place: 1}, {PlayerID: 7, Place: 2}, {PlayerID: 10, Place: 3}},
	}

	third := models.Finished{EventID: "finished:3", TournamentID: 3, ClubID: 1, Season: 2028, Results: first.Results}

	for _, game := range []models.Finished{first, first, second, third} {
		if err := s.Apply(ctx, game); err != nil {
			t.Fatal(err)
		}
	}

	var count int

	err = pool.QueryRow(ctx, "SELECT count(*) FROM processed_events").Scan(&count)
	if err != nil || count != 3 {
		t.Fatal(count, err)
	}

	club, err := store.Top(ctx, 1, 2027)
	if err != nil || len(club) != 3 || club[0] != (models.Row{PlayerID: 10, Points: 3}) {
		t.Fatal(club, err)
	}

	league, err := store.Top(ctx, 0, 2027)
	if err != nil {
		t.Fatal(err)
	}

	got := make(map[int]int)
	for _, row := range league {
		got[row.PlayerID] = row.Points
	}

	if len(league) != 3 || !maps.Equal(got, map[int]int{7: 4, 9: 4, 10: 4}) {
		t.Fatal(league)
	}

	t.Log("Клуб:", club, "Лига:", league)
}
