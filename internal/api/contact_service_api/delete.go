package contact_service_api

import (
	"context"

	pb "cards_service/contact-service/internal/pb/contacts"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ContactServiceAPI) DeleteContact(
	ctx context.Context,
	req *pb.DeleteContactRequest,
) (*pb.DeleteContactResponse, error) {
	if req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "ID должен быть положительным")
	}

	deleted, err := s.contactService.DeleteContact(ctx, req.GetId())
	if err != nil {
		return nil, status.Error(codes.Internal, "Не удалось удалить контакт")
	}

	if !deleted {
		return nil, status.Error(codes.NotFound, "Контакт не найден")
	}

	return &pb.DeleteContactResponse{}, nil
}
