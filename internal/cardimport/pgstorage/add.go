package pgstorage

import (
	"context"
	"fmt"

	"cards_service/contact-service/internal/cardimport/models"
)

func (s *PGStorage) CreateImport(ctx context.Context, item *models.CardImport) (int64, error) {
	const query = `
        INSERT INTO imports (name, phone, status)
        VALUES ($1, $2, $3)
        RETURNING id`

	var id int64
	err := s.db.QueryRow(ctx, query, item.Name, item.Phone, item.Status).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("ошибка создания импорта: %w", err)
	}
	return id, nil
}
