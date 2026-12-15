package consumer

import (
	"context"
	"encoding/json"
	"log/slog"

	"cards_service/contact-service/internal/models"
	"github.com/segmentio/kafka-go"
)

type importProcessor interface {
	Handle(ctx context.Context, event *models.ContactCreateCompleted) error
}

type ImportConsumer struct {
	processor importProcessor
	reader    *kafka.Reader
}

func NewImportConsumer(processor importProcessor, broker, topic string) *ImportConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{broker},
		GroupID: "CardImportService_group",
		Topic:   topic,
	})
	return &ImportConsumer{processor: processor, reader: reader}
}

func (c *ImportConsumer) Consume(ctx context.Context) {
	defer c.reader.Close()
	for ctx.Err() == nil {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("Ошибка чтения Kafka", "error", err)
			continue
		}

		var event models.ContactCreateCompleted
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			slog.Error("Ошибка разбора подтверждения", "error", err)
			continue
		}
		if err := c.processor.Handle(ctx, &event); err != nil {
			slog.Error("Ошибка подтверждения импорта", "error", err)
		}
	}
}
