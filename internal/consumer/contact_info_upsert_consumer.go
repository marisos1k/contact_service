package consumer

import (
	"cards_service/contact-service/internal/models"
	"context"
)

type contactInfoProcessor interface {
	Handle(ctx context.Context, contactInfo *models.Contact) (int64, error)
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
