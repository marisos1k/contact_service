package contactService

import (
	"context"

	"cards_service/contact-service/internal/models"
)

type ContactStorage interface {
	CheckDuplicate(ctx context.Context, phone string) (int64, bool, error)

	CreateContact(
		ctx context.Context,
		contact *models.Contact,
	) (int64, error)

	GetContactByID(
		ctx context.Context,
		id int64,
	) (*models.Contact, error)

	DeleteContact(ctx context.Context, id int64) (bool, error)

	GetContacts(
		ctx context.Context,
	) ([]*models.Contact, error)
}

type ContactCache interface {
	Get(ctx context.Context, id int64) (*models.Contact, error)
	Set(ctx context.Context, contact *models.Contact) error
	Delete(ctx context.Context, id int64) error
}

type ContactService struct {
	contactCache   ContactCache
	contactStorage ContactStorage
	minNameLen     int
	maxNameLen     int
}

func NewContactService(
	ctx context.Context,
	cache ContactCache,
	contactStorage ContactStorage,
	minNameLen int, maxNameLen int) *ContactService {
	return &ContactService{
		contactCache:   cache,
		contactStorage: contactStorage,
		minNameLen:     minNameLen,
		maxNameLen:     maxNameLen,
	}
}
