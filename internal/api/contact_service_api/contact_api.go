package contact_service_api

import (
	"context"

	"cards_service/contact-service/internal/models"
	pb "cards_service/contact-service/internal/pb/contacts"
)

type contactService interface {
	CreateContact(
		ctx context.Context,
		contact *models.Contact,
	) (int64, error)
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
