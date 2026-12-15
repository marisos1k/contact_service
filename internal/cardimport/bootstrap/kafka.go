package bootstrap

import (
	"fmt"

	"cards_service/contact-service/config"
	"cards_service/contact-service/internal/cardimport/consumer"
	"cards_service/contact-service/internal/cardimport/producer"
	"cards_service/contact-service/internal/cardimport/services/importService"
	"cards_service/contact-service/internal/cardimport/services/processorService"
)

func InitImportProducer(cfg *config.Config) *producer.ImportProducer {
	broker := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	return producer.NewImportProducer(broker, cfg.Kafka.ContactInfoUpsertTopicName)
}

func InitImportProcessor(service *importService.ImportService) *processorService.ImportProcessor {
	return processorService.NewImportProcessor(service)
}

func InitImportConsumer(cfg *config.Config, processor *processorService.ImportProcessor) *consumer.ImportConsumer {
	broker := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	return consumer.NewImportConsumer(processor, broker, cfg.Kafka.ContactInfoEventTopicName)
}
