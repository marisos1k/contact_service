package bootstrap

import (
	"context"

	"cards_service/contact-service/config"
	"cards_service/contact-service/internal/pgstorage"
	"cards_service/contact-service/internal/services/contactService"
)

func InitContactService(
	storage *pgstorage.PGStorage,
	cache contactService.ContactCache,
	cfg *config.Config,
) *contactService.ContactService {

	return contactService.NewContactService(
		context.Background(),
		cache,
		storage,
		cfg.ContactServiceSettings.MinNameLen,
		cfg.ContactServiceSettings.MaxNameLen,
	)
}
