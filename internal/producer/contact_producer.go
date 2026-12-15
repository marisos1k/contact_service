package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"cards_service/contact-service/internal/models"
	"github.com/segmentio/kafka-go"
)

type messageWriter interface {
	WriteMessages(context.Context, ...kafka.Message) error
	Close() error
}

type ContactProducer struct {
	writer messageWriter
	topic  string
}

func NewContactProducer(broker, topic string) *ContactProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        topic,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		BatchSize:    1,
	}
	return &ContactProducer{writer: writer, topic: topic}
}

func (p *ContactProducer) PublishCompleted(ctx context.Context, event models.ContactCreateCompleted) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("кодирование события: %w", err)
	}

	message := kafka.Message{
		Key:   []byte(strconv.FormatInt(event.ImportID, 10)),
		Value: data,
	}
	if err := p.writer.WriteMessages(ctx, message); err != nil {
		return fmt.Errorf("отправка в %s: %w", p.topic, err)
	}
	return nil
}

func (p *ContactProducer) Close() error {
	return p.writer.Close()
}
