package producer

import (
	"context"
	"encoding/json"

	"cards_service/contact-service/internal/models"
	"github.com/segmentio/kafka-go"
)

type ImportProducer struct {
	writer *kafka.Writer
}

func NewImportProducer(broker, topic string) *ImportProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        topic,
		RequiredAcks: kafka.RequireAll,
		BatchSize:    1,
	}
	return &ImportProducer{writer: writer}
}

func (p *ImportProducer) PublishRequested(ctx context.Context, request models.ContactCreateRequested) error {
	data, err := json.Marshal(request)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{Value: data})
}

func (p *ImportProducer) Close() error {
	return p.writer.Close()
}
