package contactService

import (
	"context"

	"cards_service/contact-service/internal/models"
)

func (s *ContactService) CreateContact(
	ctx context.Context,
	contact *models.Contact,
) (int64, error) {

	if err := s.validateContact(contact); err != nil {
		return 0, err
	}

	return s.contactStorage.CreateContact(ctx, contact)
}
