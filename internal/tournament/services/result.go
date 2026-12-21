package service

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"example.com/tournaments/internal/tournament/models"
)

// сбор сообщения для отправки в рейтинг
func (t *Tournament) BuildFinishedEvent() (models.FinishedEvent, error) {
	if t.ID <= 0 || t.Status != Finished {
		return models.FinishedEvent{}, errors.New("нужен завершённый турнир с ID")
	}

	event := models.FinishedEvent{
		EventID:      fmt.Sprintf("finished:%d", t.ID),
		TournamentID: t.ID,
		ClubID:       t.ClubID,
		Season:       t.StartsAt.In(time.FixedZone("UTC+5", 5*3600)).Year(),
	}

	for id, place := range t.Places {
		event.Results = append(event.Results, models.Result{PlayerID: id, Place: place})
	}

	sort.Slice(event.Results, func(i, j int) bool {
		return event.Results[i].Place < event.Results[j].Place
	})

	return event, nil
}
