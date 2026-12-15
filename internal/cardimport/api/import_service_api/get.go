package import_service_api

import (
	"context"
	"errors"

	"cards_service/contact-service/internal/cardimport/models"
	"cards_service/contact-service/internal/cardimport/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *ImportServiceAPI) GetImport(ctx context.Context, req *pb.GetImportRequest) (*pb.CardImport, error) {
	item, err := s.service.GetImport(ctx, req.GetId())
	if errors.Is(err, models.ErrImportNotFound) {
		return nil, status.Error(codes.NotFound, "Импорт не найден")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка чтения импорта")
	}
	return mapImport(item), nil
}

func (s *ImportServiceAPI) GetImports(ctx context.Context, _ *pb.GetImportsRequest) (*pb.GetImportsResponse, error) {
	items, err := s.service.GetImports(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка чтения импортов")
	}

	var result []*pb.CardImport
	for _, item := range items {
		result = append(result, mapImport(item))
	}
	return &pb.GetImportsResponse{Imports: result}, nil
}
