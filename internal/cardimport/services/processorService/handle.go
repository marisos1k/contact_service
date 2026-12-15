package processorService

import (
	"context"
	"errors"

	imports "cards_service/contact-service/internal/cardimport/models"
	"cards_service/contact-service/internal/models"
)

type importService interface {
	CompleteImport(ctx context.Context, id, contactID int64) error
}

type ImportProcessor struct {
	service importService
}

func NewImportProcessor(service importService) *ImportProcessor {
	return &ImportProcessor{service: service}
}

func (p *ImportProcessor) Handle(ctx context.Context, event *models.ContactCreateCompleted) error {
	if event.Status != imports.Completed || event.ImportID <= 0 || event.ContactID <= 0 {
		return errors.New("некорректное подтверждение импорта")
	}
	return p.service.CompleteImport(ctx, event.ImportID, event.ContactID)
}
