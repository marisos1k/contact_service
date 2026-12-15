package processorService

import (
	"cards_service/contact-service/internal/models"
	"context"
)

func (p *ContactInfoProcessor) Handle(ctx context.Context, contactInfo *models.Contact) (int64, error) {
	return p.contactService.CreateContact(ctx, contactInfo)
}
