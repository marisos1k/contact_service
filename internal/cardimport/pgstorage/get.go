package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"cards_service/contact-service/internal/cardimport/models"
	"github.com/jackc/pgx/v5"
)

const selectImports = `
    SELECT id, name, phone, status, COALESCE(contact_id, 0)
    FROM imports`

func scanImport(row pgx.Row) (*models.CardImport, error) {
	var item models.CardImport
	err := row.Scan(&item.ID, &item.Name, &item.Phone, &item.Status, &item.ContactID)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *PGStorage) GetImport(ctx context.Context, id int64) (*models.CardImport, error) {
	row := s.db.QueryRow(ctx, selectImports+" WHERE id = $1", id)
	item, err := scanImport(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrImportNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("ошибка получения импорта: %w", err)
	}
	return item, nil
}

func (s *PGStorage) GetImports(ctx context.Context) ([]*models.CardImport, error) {
	rows, err := s.db.Query(ctx, selectImports+" ORDER BY id DESC")
	if err != nil {
		return nil, fmt.Errorf("ошибка получения импортов: %w", err)
	}
	defer rows.Close()

	var imports []*models.CardImport
	for rows.Next() {
		item, err := scanImport(rows)
		if err != nil {
			return nil, err
		}
		imports = append(imports, item)
	}
	return imports, rows.Err()
}
