package import_service_api

import (
	"cards_service/contact-service/internal/recognition"
	"context"

	"cards_service/contact-service/internal/cardimport/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ImportServiceAPI) ImportCard(ctx context.Context, req *pb.ImportCardRequest) (*pb.CardImport, error) {
	item, err := s.service.ImportCard(ctx, req.GetImage())
	if err == recognition.ErrPhoto {
		return nil, status.Error(codes.InvalidArgument, "Проверьте фото и читаемость контактных данных")
	}
	if err == recognition.ErrService {
		return nil, status.Error(codes.Unavailable, err.Error())
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "Не удалось сохранить импорт")
	}
	return mapImport(item), nil
}
