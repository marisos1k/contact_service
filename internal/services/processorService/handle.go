package processorService

import (
	"context"
	"fmt"
	"log/slog"

	"cards_service/contact-service/internal/models"
)

func (p *ContactInfoProcessor) Handle(ctx context.Context, request *models.ContactCreateRequested) error {
	if request.ImportID < 0 {
		return fmt.Errorf("некорректный import_id: %d", request.ImportID)
	}

	id, err := p.contactService.CreateContact(ctx, &request.Contact)
	if err != nil {
		return err
	}

	if request.ImportID == 0 {
		slog.Info("Контакт создан без подтверждения импорта", "contact_id", id)
		return nil
	}

	event := models.ContactCreateCompleted{ImportID: request.ImportID, ContactID: id, Status: "COMPLETED"}
	if err := p.producer.PublishCompleted(ctx, event); err != nil {
		return fmt.Errorf("контакт %d создан, не удалось подтвердить импорт %d: %w", id, request.ImportID, err)
	}
	slog.Info("Подтверждение импорта отправлено", "import_id", request.ImportID, "contact_id", id)
	return nil
}
