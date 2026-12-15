package contact_service_api

import (
	"context"

	"cards_service/contact-service/internal/models"
	pb "cards_service/contact-service/internal/pb/contacts"
)

type contactService interface {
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

type ContactServiceAPI struct {
	pb.UnimplementedContactServiceServer
	contactService contactService
}

func NewContactServiceAPI(
	contactService contactService,
) *ContactServiceAPI {

	return &ContactServiceAPI{
		contactService: contactService,
	}
}
