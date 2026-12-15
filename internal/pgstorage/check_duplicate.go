package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (s *PGStorage) CheckDuplicate(ctx context.Context, phone string) (int64, bool, error) {
	const query = "SELECT id FROM contacts WHERE phone = $1"

	var id int64
	err := s.db.QueryRow(ctx, query, phone).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("ошибка проверки дубликата: %w", err)
	}
	return id, true, nil
}
