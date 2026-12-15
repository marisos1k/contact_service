package pgstorage

import (
	"context"
	"fmt"

	"cards_service/contact-service/internal/cardimport/models"
)

func (s *PGStorage) UpdateStatus(ctx context.Context, id int64, status string, contactID int64) error {
	const query = `
        UPDATE imports
        SET status = $2, contact_id = NULLIF($3::bigint, 0)
        WHERE id = $1 AND status = $4`

	_, err := s.db.Exec(ctx, query, id, status, contactID, models.Pending)
	if err != nil {
		return fmt.Errorf("ошибка обновления импорта: %w", err)
	}
	return nil
}
