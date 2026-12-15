package contactService

import (
	"context"

	"cards_service/contact-service/internal/models"
)

func (s *ContactService) GetContacts(
	ctx context.Context,
) ([]*models.Contact, error) {

	return s.contactStorage.GetContacts(ctx)
}
