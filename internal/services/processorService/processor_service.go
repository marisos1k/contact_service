package processorService

import (
	"cards_service/contact-service/internal/models"
	"context"
)

type contactService interface {
	CreateContact(ctx context.Context, contactInfo *models.Contact) (int64, error)
}

type ContactInfoProcessor struct {
	contactService contactService
}

func NewContactInfoProcessor(contactService contactService) *ContactInfoProcessor {
	return &ContactInfoProcessor{
		contactService: contactService,
	}
}
