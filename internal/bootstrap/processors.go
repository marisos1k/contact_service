package bootstrap

import (
	"cards_service/contact-service/internal/services/contactService"
	"cards_service/contact-service/internal/services/processorService"
)

func InitContactInfoProcessor(contactService *contactService.ContactService) *processorService.ContactInfoProcessor {
	return processorService.NewContactInfoProcessor(contactService)
}
