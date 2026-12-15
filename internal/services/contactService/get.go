package contactService

import (
	"context"
	"log/slog"

	"cards_service/contact-service/internal/models"
)

func (s *ContactService) GetContactByID(
	ctx context.Context,
	id int64,
) (*models.Contact, error) {

	contact, err := s.contactCache.Get(ctx, id)
	if err != nil {
		slog.Warn("Ошибка чтения Redis", "error", err)
	} else if contact != nil {
		slog.Info("Контакт получен из Redis", "id", id)
		return contact, nil
	}

	contact, err = s.contactStorage.GetContactByID(ctx, id)
	if err != nil {
		return nil, err
	}
	slog.Info("Контакт получен из PostgreSQL", "id", id)

	if err := s.contactCache.Set(ctx, contact); err != nil {
		slog.Warn("Ошибка записи Redis", "error", err)
	}
	return contact, nil
}
