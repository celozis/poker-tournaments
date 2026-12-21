package service

import (
	"maps"
	"testing"

	"example.com/tournaments/internal/rating/models"
)

func TestCalculateRows(t *testing.T) {
	game := models.Finished{
		EventID: "finished:42", TournamentID: 42, ClubID: 1, Season: 2027,
		Results: []models.Result{
			{PlayerID: 7, Place: 2},
			{PlayerID: 9, Place: 3},
			{PlayerID: 10, Place: 1},
		},
	}

	rows, err := CalculateRows(game)
	if err != nil {
		t.Fatal(err)
	}

	got := make(map[int]int)
	for _, row := range rows {
		got[row.PlayerID] = row.Points
	}

	want := map[int]int{7: 2, 9: 1, 10: 3}
	if len(rows) != 3 || !maps.Equal(got, want) {
		t.Fatal(rows)
	}
	t.Log(got)

	game.Results[0].Place = 1
	if _, err := CalculateRows(game); err == nil {
		t.Fatal("приняли два первых места")
	}
}

func TestCalculatePointsForPlace(t *testing.T) {
	for place, want := range map[int]int{1: 20, 4: 17, 20: 1} {
		got, err := CalculatePointsForPlace(place, 20)
		if err != nil || got != want {
			t.Fatal(place, got, err)
		}
	}

	for _, place := range []int{0, 21} {
		if _, err := CalculatePointsForPlace(place, 20); err == nil {
			t.Fatal(place)
		}
	}
}

func TestInvalidResults(t *testing.T) {
	game := models.Finished{EventID: "finished:42", TournamentID: 42, ClubID: 1, Season: 2027}

	for _, results := range [][]models.Result{
		{{PlayerID: 7, Place: 1}},
		{{PlayerID: 7, Place: 1}, {PlayerID: 7, Place: 2}},
		{{PlayerID: 7, Place: 1}, {PlayerID: 9, Place: 3}},
	} {
		game.Results = results
		if _, err := CalculateRows(game); err == nil {
			t.Fatal(results)
		}
	}

	game.EventID = ""
	game.Results = []models.Result{{PlayerID: 7, Place: 1}, {PlayerID: 9, Place: 2}}
	if _, err := CalculateRows(game); err == nil {
		t.Fatal("приняли событие без ID")
	}
}
