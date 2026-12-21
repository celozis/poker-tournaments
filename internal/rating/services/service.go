package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"example.com/tournaments/internal/rating/models"
	"example.com/tournaments/internal/rating/storage"
	"github.com/redis/go-redis/v9"
)

var ErrInvalidEvent = errors.New("неверные данные события")

// указатель на хранилище pg
type RatingService struct {
	store *storage.Postgres
	cache *redis.Client
}

// получает хранилище и создает для него сервис
func New(store *storage.Postgres, cache *redis.Client) *RatingService {
	return &RatingService{store: store, cache: cache}
}

// создание ключа в виде строки для
func makeKey(clubID, season int) string {
	if clubID == 0 {
		return fmt.Sprintf("rating:league:%d", season)
	}

	return fmt.Sprintf("rating:club:%d:%d", clubID, season)
}

// применить результаты турнира к рейтингу (расчитать очки и сохранить)
func (s *RatingService) Apply(ctx context.Context, game models.Finished) error {
	rows, err := CalculateRows(game)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}

	if err := s.store.Save(ctx, game, rows); err != nil {
		return err
	}

	if s.cache != nil {
		err := s.cache.Del(ctx, makeKey(game.ClubID, game.Season), makeKey(0, game.Season)).Err()

		if err != nil {
			log.Println("Redis DEL:", err)
		}
	}


	return nil
}

// получить топ игроков (рейтинг)
func (s *RatingService) Top(ctx context.Context, clubID, season int) ([]models.Row, error) {
	if s.cache == nil {
		return s.store.Top(ctx, clubID, season)
	}

	key := makeKey(clubID, season)

	data, err := s.cache.Get(ctx, key).Bytes()
	if err == nil {
		var rows []models.Row

		if json.Unmarshal(data, &rows) == nil {
			log.Println("hit", key)
			return rows, nil
		}
	} else if err != redis.Nil {
		log.Println("fallback", key, err)
		return s.store.Top(ctx, clubID, season)
	}

	log.Println("miss", key)

	rows, err := s.store.Top(ctx, clubID, season)
	if err != nil {
		return nil, err
	}

	data, err = json.Marshal(rows)
	if err == nil {
		if err := s.cache.Set(ctx, key, data, time.Minute).Err(); err != nil {
			log.Println("Redis SET:", err)
		}
	}

	return rows, nil
}
