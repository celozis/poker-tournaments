package service

import (
	"errors"
	"fmt"
	"time"
)

// Структура турнира, содержит все данные о нем
type Tournament struct {
	ID       int
	ClubID   int
	StartsAt time.Time
	Capacity int
	Scores   map[int]int
	Places   map[int]int
	Status   string
}

const (
	Open     = "open"
	Running  = "running"
	Finished = "finished"
)

var ErrFull = errors.New("места закончились")

// Записать игрока на турнир (по его ID)
func (tournament *Tournament) Register(playerId int) error {
	if tournament.Status != Open {
		return errors.New("Турнир закрыт для записи.")
	}
	if len(tournament.Scores) >= tournament.Capacity {
		return ErrFull
	}
	if playerId <= 0 {
		return errors.New("Ошибка: Id не может быть <= 0.")
	} else if _, ok := tournament.Scores[playerId]; ok {
		return errors.New("Ошибка: игрок уже записан.")
	} else {
		tournament.Scores[playerId] = 0
		return nil
	}
}

// сколько мест осталось для записи
func (t *Tournament) SpotsLeft() int {
	return t.Capacity - len(t.Scores)
}

// выпиать игрока с турнира, если он записан
func (t *Tournament) Unregister(playerId int) error {

	if t.Status != Open {
		return errors.New("Турнир начался, отписаться нельзя.")
	}
	if _, ok := t.Scores[playerId]; !ok {
		return errors.New("Ошибка: такой игрок не записан.")
	} else {
		delete(t.Scores, playerId)
		return nil
	}

}

// возвращает, сколько людей еще в игре (идущий турнир)
func (t *Tournament) ActivePlayers() int {
	return len(t.Scores) - len(t.Places)
}

// выбить игрока, и завершить турнир, если остался только 1
func (t *Tournament) Knockout(playerID int) (place int, finished bool, err error) {
	if _, ok := t.Scores[playerID]; !ok {
		return 0, false, errors.New("Такого игрока нет на турнире.")
	}
	if t.Status == Finished {
		return 0, false, errors.New("Этот урнир уже завершился.")
	}
	if _, ok := t.Places[playerID]; ok {
		return 0, false, errors.New("Этот игрок уже выбыл.")
	}
	if t.ActivePlayers() < 2 {
		return 0, false, errors.New("В турнире остался 1 ирок... Он должен быть завершен 🤔")
	}

	place = t.ActivePlayers()
	t.Places[playerID] = place
	t.Status = Running

	if place == 2 {
		for id := range t.Scores {
			if _, hasPlace := t.Places[id]; !hasPlace {
				t.Places[id] = 1
				break
			}
		}
		t.Status = Finished
		return place, true, nil
	}

	return place, false, nil
}

// создать новый турнир (id клуба, сколько мест, время начала)
func NewTournament(clubId int, capacity int, startsAt time.Time) (*Tournament, error) {
	if capacity < 1 {
		return nil, fmt.Errorf("%w: в турнире должно быть хотя бы одно место", ErrInvalid)
	}
	return &Tournament{ClubID: clubId, StartsAt: startsAt, Capacity: capacity, Scores: make(map[int]int), Places: make(map[int]int), Status: Open}, nil
}
