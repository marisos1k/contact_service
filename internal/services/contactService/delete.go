package contactService

import (
	"context"
	"log/slog"
)

func (s *ContactService) DeleteContact(ctx context.Context, id int64) (bool, error) {
	deleted, err := s.contactStorage.DeleteContact(ctx, id)
	if err != nil {
		return false, err
	}

	if err := s.contactCache.Delete(ctx, id); err != nil {
		slog.Warn("Ошибка удаления из Redis", "id", id, "error", err)
	}
	return deleted, nil
}
