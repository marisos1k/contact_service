package import_service_api

import (
	"context"

	"cards_service/contact-service/internal/cardimport/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ImportServiceAPI) ImportCard(ctx context.Context, _ *pb.ImportCardRequest) (*pb.CardImport, error) {
	item, err := s.service.ImportCard(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "Не удалось сохранить импорт")
	}
	return mapImport(item), nil
}
