package consumer

import (
	"cards_service/contact-service/internal/models"
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

func (c *ContactInfoUpsertConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.kafkaBroker,
		GroupID:           "ContactService_group",
		Topic:             c.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("Ошибка чтения Kafka", "error", err)
			continue
		}

		var request models.ContactCreateRequested
		if err := json.Unmarshal(msg.Value, &request); err != nil {
			slog.Error("Ошибка разбора запроса на создание контакта", "error", err)
			continue
		}

		if err := c.contactInfoProcessor.Handle(ctx, &request); err != nil {
			slog.Error("Ошибка обработки контакта", "import_id", request.ImportID, "error", err)
		}
	}
}
