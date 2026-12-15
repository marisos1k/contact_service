package pgstorage

import (
	"context"
	"fmt"
)

func (s *PGStorage) DeleteContact(ctx context.Context, id int64) (bool, error) {
	const query = "DELETE FROM contacts WHERE id = $1"

	result, err := s.db.Exec(ctx, query, id)
	if err != nil {
		return false, fmt.Errorf("ошибка удаления контакта: %w", err)
	}

	return result.RowsAffected() > 0, nil
}
