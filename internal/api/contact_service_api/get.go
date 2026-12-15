package contact_service_api

import (
	"context"

	pb "cards_service/contact-service/internal/pb/contacts"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ContactServiceAPI) GetContactByID(
	ctx context.Context,
	req *pb.GetContactByIDRequest,
) (*pb.Contact, error) {

	if req.GetId() <= 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"ID должен быть положительным",
		)
	}

	contact, err := s.contactService.GetContactByID(
		ctx,
		req.GetId(),
	)

	if err != nil {
		return nil, status.Error(
			codes.Internal,
			"Не удалось получить контакт",
		)
	}

	return &pb.Contact{
		Id:       contact.ID,
		Name:     contact.Name,
		Phone:    contact.Phone,
		Email:    contact.Email,
		Company:  contact.Company,
		Position: contact.Position,
	}, nil
}
