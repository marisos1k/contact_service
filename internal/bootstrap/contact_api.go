package bootstrap

import (
	server "cards_service/contact-service/internal/api/contact_service_api"
	"cards_service/contact-service/internal/services/contactService"
)

func InitContactServiceAPI(
	contactService *contactService.ContactService,
) *server.ContactServiceAPI {

	return server.NewContactServiceAPI(contactService)
}
