package importService

import (
	"context"
	"log/slog"
	"time"

	"cards_service/contact-service/internal/cardimport/models"
	events "cards_service/contact-service/internal/models"
)

func (s *ImportService) ImportCard(ctx context.Context, image string) (*models.CardImport, error) {
	contact, err := recognize(ctx, image)
	if err != nil {
		return nil, err
	}
	item := &models.CardImport{
		Name:   contact.Name,
		Phone:  contact.Phone,
		Status: models.Pending,
	}

	id, err := s.storage.CreateImport(ctx, item)
	if err != nil {
		return nil, err
	}
	item.ID = id

	go s.process(id, contact)
	return item, nil
}

func (s *ImportService) process(id int64, contact events.Contact) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	contactID, exists, err := s.client.CheckDuplicate(ctx, contact.Phone)
	if err != nil {
		s.fail(id, err)
		return
	}
	if exists {
		if err := s.storage.UpdateStatus(ctx, id, models.Duplicate, contactID); err != nil {
			slog.Error("Ошибка обновления импорта", "id", id, "error", err)
		}
		return
	}

	request := events.ContactCreateRequested{
		ImportID: id,
		Contact:  contact,
	}
	if err := s.producer.PublishRequested(ctx, request); err != nil {
		s.fail(id, err)
	}
}

func (s *ImportService) fail(id int64, cause error) {
	slog.Error("Ошибка импорта", "id", id, "error", cause)
	if err := s.storage.UpdateStatus(context.Background(), id, models.Failed, 0); err != nil {
		slog.Error("Ошибка обновления импорта", "id", id, "error", err)
	}
}
