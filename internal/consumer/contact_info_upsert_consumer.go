package consumer

import (
	"cards_service/contact-service/internal/models"
	"context"
)

type contactInfoProcessor interface {
	Handle(ctx context.Context, request *models.ContactCreateRequested) error
}

type ContactInfoUpsertConsumer struct {
	contactInfoProcessor contactInfoProcessor
	kafkaBroker          []string
	topicName            string
}

func NewContactInfoUpsertConsumer(contactInfoProcessor contactInfoProcessor, kafkaBroker []string, topicName string) *ContactInfoUpsertConsumer {
	return &ContactInfoUpsertConsumer{
		contactInfoProcessor: contactInfoProcessor,
		kafkaBroker:          kafkaBroker,
		topicName:            topicName,
	}
}
