package importService

import (
	"context"

	"cards_service/contact-service/internal/cardimport/models"
)

func (s *ImportService) GetImport(ctx context.Context, id int64) (*models.CardImport, error) {
	return s.storage.GetImport(ctx, id)
}

func (s *ImportService) GetImports(ctx context.Context) ([]*models.CardImport, error) {
	return s.storage.GetImports(ctx)
}

func (s *ImportService) CompleteImport(ctx context.Context, id, contactID int64) error {
	return s.storage.UpdateStatus(ctx, id, models.Completed, contactID)
}
