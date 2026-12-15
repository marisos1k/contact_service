package contact_service_api

import (
	"context"

	pb "cards_service/contact-service/internal/pb/contacts"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ContactServiceAPI) GetContacts(
	ctx context.Context,
	req *pb.GetContactsRequest,
) (*pb.GetContactsResponse, error) {

	contacts, err := s.contactService.GetContacts(ctx)

	if err != nil {
		return nil, status.Error(
			codes.Internal,
			"Не удалось получить контакты",
		)
	}

	var result []*pb.Contact

	for _, contact := range contacts {
		result = append(result, &pb.Contact{
			Id:       contact.ID,
			Name:     contact.Name,
			Phone:    contact.Phone,
			Email:    contact.Email,
			Company:  contact.Company,
			Position: contact.Position,
		})
	}

	return &pb.GetContactsResponse{
		Contacts: result,
	}, nil
}
