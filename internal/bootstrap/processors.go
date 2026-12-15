package bootstrap

import (
	"cards_service/contact-service/internal/producer"
	"cards_service/contact-service/internal/services/contactService"
	"cards_service/contact-service/internal/services/processorService"
)

func InitContactInfoProcessor(service *contactService.ContactService, publisher *producer.ContactProducer) *processorService.ContactInfoProcessor {
	return processorService.NewContactInfoProcessor(service, publisher)
}
