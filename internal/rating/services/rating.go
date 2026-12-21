package service

import (
	"errors"
	"fmt"
	"math"

	"example.com/tournaments/internal/rating/models"
)

func CalculatePointsForPlace(place, players int) (int, error) {
	if players < 2 || place < 1 || place > players {
		return 0, errors.New("неверное место или число игроков")
	}
	return players + 1 - place, nil
}

// принимает игру, считает сколько очков дать каждому игроку, возвращает строки id: сколько очков
func CalculateRows(game models.Finished) ([]models.Row, error) {
	if game.EventID != fmt.Sprintf("finished:%d", game.TournamentID) {
		return nil, errors.New("неверный event_id")
	}
	if game.TournamentID <= 0 || game.ClubID <= 0 || game.Season <= 0 {
		return nil, errors.New("неверные данные турнира")
	}
	// В PostgreSQL эти поля имеют тип integer.
	if game.TournamentID > math.MaxInt32 || game.ClubID > math.MaxInt32 || game.Season > math.MaxInt32 {
		return nil, errors.New("данные турнира выходят за пределы integer")
	}

	players := len(game.Results)
	if players < 2 {
		return nil, errors.New("нужно минимум два игрока")
	}

	seenPlayers := make(map[int]bool)
	seenPlaces := make(map[int]bool)
	rows := []models.Row{}

	for _, result := range game.Results {
		if result.PlayerID <= 0 || result.PlayerID > math.MaxInt32 || seenPlayers[result.PlayerID] {
			return nil, errors.New("неверный или повторный ID игрока")
		}

		if seenPlaces[result.Place] {
			return nil, errors.New("место уже занято")
		}

		points, err := CalculatePointsForPlace(result.Place, players)
		if err != nil {
			return nil, err
		}

		seenPlayers[result.PlayerID] = true
		seenPlaces[result.Place] = true
		rows = append(rows, models.Row{PlayerID: result.PlayerID, Points: points})
	}

	return rows, nil
}
