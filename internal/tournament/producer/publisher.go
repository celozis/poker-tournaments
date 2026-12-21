package producer

import (
	"context"
	"log"
	"strconv"
	"time"

	"example.com/tournaments/internal/tournament/storage"
	"github.com/segmentio/kafka-go"
)

func Run(ctx context.Context, store *storage.Postgres, addr string) {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(addr),
		Topic:        "tournament.finished",
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		BatchSize:    1,
		MaxAttempts:  1,
		WriteTimeout: 3 * time.Second,
	}
	defer writer.Close()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			if err := sendNext(ctx, store, writer); err != nil {
				log.Println("outbox:", err)
			}
		}
	}
}

func sendNext(ctx context.Context, store *storage.Postgres, writer *kafka.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	id, payload, err := store.NextEvent(ctx)
	if err != nil || id == 0 {
		return err
	}

	msg := kafka.Message{Key: []byte(strconv.Itoa(id)), Value: payload}

	if err := writer.WriteMessages(ctx, msg); err != nil {
		return err
	}

	return store.MarkSent(ctx, id)
}