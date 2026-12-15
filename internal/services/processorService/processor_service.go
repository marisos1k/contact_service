package processorService

import (
	"context"

	"cards_service/contact-service/internal/models"
)

type contactService interface {
	CreateContact(ctx context.Context, contactInfo *models.Contact) (int64, error)
}

type contactProducer interface {
	PublishCompleted(ctx context.Context, event models.ContactCreateCompleted) error
}

type ContactInfoProcessor struct {
	contactService contactService
	producer       contactProducer
}

func NewContactInfoProcessor(service contactService, producer contactProducer) *ContactInfoProcessor {
	return &ContactInfoProcessor{
		contactService: service,
		producer:       producer,
	}
}
