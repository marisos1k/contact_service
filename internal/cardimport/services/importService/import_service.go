package importService

import (
	"context"

	"cards_service/contact-service/internal/cardimport/models"
	events "cards_service/contact-service/internal/models"
)

type ImportStorage interface {
	CreateImport(
		ctx context.Context,
		item *models.CardImport) (int64, error)
	GetImport(
		ctx context.Context,
		id int64) (*models.CardImport, error)
	GetImports(
		ctx context.Context) ([]*models.CardImport, error)
	UpdateStatus(ctx context.Context,
		id int64, status string,
		contactID int64) error
}

type contactClient interface {
	CheckDuplicate(
		ctx context.Context,
		phone string) (int64, bool, error)
}

type importProducer interface {
	PublishRequested(
		ctx context.Context,
		request events.ContactCreateRequested) error
}

type ImportService struct {
	storage  ImportStorage
	client   contactClient
	producer importProducer
}

func NewImportService(storage ImportStorage, client contactClient, producer importProducer) *ImportService {
	return &ImportService{
		storage:  storage,
		client:   client,
		producer: producer,
	}
}
