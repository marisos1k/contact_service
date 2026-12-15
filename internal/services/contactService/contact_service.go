package contactService

import (
	"context"

	"cards_service/contact-service/internal/models"
)

type ContactStorage interface {
	CreateContact(
		ctx context.Context,
		contact *models.Contact,
	) (int64, error)
}

type ContactService struct {
	contactStorage ContactStorage
	minNameLen     int
	maxNameLen     int
}

func NewContactService(
	ctx context.Context, contactStorage ContactStorage,
	minNameLen int, maxNameLen int) *ContactService {
	return &ContactService{
		contactStorage: contactStorage,
		minNameLen:     minNameLen,
		maxNameLen:     maxNameLen,
	}
}
