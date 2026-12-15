package contact_service_api

import (
	"context"
	"strings"

	pb "cards_service/contact-service/internal/pb/contacts"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ContactServiceAPI) CheckDuplicate(
	ctx context.Context,
	req *pb.CheckDuplicateRequest,
) (*pb.CheckDuplicateResponse, error) {
	if strings.TrimSpace(req.GetPhone()) == "" {
		return nil, status.Error(codes.InvalidArgument, "Номер телефона обязателен")
	}

	id, exists, err := s.contactService.CheckDuplicate(ctx, req.GetPhone())
	if err != nil {
		return nil, status.Error(codes.Internal, "Не удалось проверить дубликат")
	}

	return &pb.CheckDuplicateResponse{
		Exists:    exists,
		ContactId: id,
	}, nil
}
