package contact_service_api

import (
	"context"

	"cards_service/contact-service/internal/models"
	pb "cards_service/contact-service/internal/pb/contacts"
)

func (s *ContactServiceAPI) CreateContact(
	ctx context.Context,
	req *pb.CreateContactRequest,
) (*pb.CreateContactResponse, error) {

	contact := &models.Contact{
		Name:     req.GetName(),
		Phone:    req.GetPhone(),
		Email:    req.GetEmail(),
		Company:  req.GetCompany(),
		Position: req.GetPosition(),
	}

	id, err := s.contactService.CreateContact(ctx, contact)
	if err != nil {
		return nil, err
	}

	return &pb.CreateContactResponse{
		Id: id,
	}, nil
}
