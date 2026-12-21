package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"example.com/tournaments/internal/rating/models"
	service "example.com/tournaments/internal/rating/services"
	"github.com/segmentio/kafka-go"
)

func Run(ctx context.Context, s *service.RatingService, addr string) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{addr},
		Topic:          "tournament.finished",
		GroupID:        "rating-v1",
		StartOffset:    kafka.FirstOffset,
		CommitInterval: 0,
	})
	defer reader.Close()

	for ctx.Err() == nil {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}

			log.Println("Kafka:", err)
			time.Sleep(time.Second)
			continue
		}

		for ctx.Err() == nil {
			err = handle(ctx, s, reader, msg)
			if err == nil {
				break
			}

			log.Println("Ошибка обработки, offset:", msg.Offset, err)
			time.Sleep(2 * time.Second)
		}
	}
}

func handle(ctx context.Context, s *service.RatingService, reader *kafka.Reader, msg kafka.Message) error {
	var game models.Finished

	if err := json.Unmarshal(msg.Value, &game); err != nil {
		return skipInvalid(ctx, reader, msg, err)
	}

	if err := s.Apply(ctx, game); err != nil {
		if errors.Is(err, service.ErrInvalidEvent) {
			return skipInvalid(ctx, reader, msg, err)
		}
		return err
	}

	if err := reader.CommitMessages(ctx, msg); err != nil {
		return err
	}

	log.Println("Обработано:", game.EventID, "partition:", msg.Partition, "offset:", msg.Offset)
	return nil
}

func skipInvalid(ctx context.Context, reader *kafka.Reader, msg kafka.Message, reason error) error {
	log.Println("Некорректное событие, пропускаем:", msg.Topic, "partition:", msg.Partition, "offset:", msg.Offset, reason)
	return reader.CommitMessages(ctx, msg)
}
