package import_service_api

import (
	"context"

	"cards_service/contact-service/internal/cardimport/models"
	"cards_service/contact-service/internal/cardimport/pb"
)

type importService interface {
	ImportCard(ctx context.Context, image string) (*models.CardImport, error)
	GetImport(ctx context.Context, id int64) (*models.CardImport, error)
	GetImports(ctx context.Context) ([]*models.CardImport, error)
}

type ImportServiceAPI struct {
	pb.UnimplementedCardImportServiceServer
	service importService
}

func NewImportServiceAPI(service importService) *ImportServiceAPI {
	return &ImportServiceAPI{service: service}
}

func mapImport(item *models.CardImport) *pb.CardImport {
	return &pb.CardImport{
		Id:        item.ID,
		Name:      item.Name,
		Phone:     item.Phone,
		Status:    item.Status,
		ContactId: item.ContactID,
	}
}
