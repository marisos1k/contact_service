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
			slog.Error("ContactInfoUpsertConsumer.consume error", "error", err.Error())
		}
		var contactInfo *models.Contact
		err = json.Unmarshal(msg.Value, &contactInfo)
		if err != nil {
			slog.Error("parce", "error", err)
			continue
		}
		_, err = c.contactInfoProcessor.Handle(ctx, contactInfo)
		if err != nil {
			slog.Error("Handle", "error", err)
		}
	}
}
