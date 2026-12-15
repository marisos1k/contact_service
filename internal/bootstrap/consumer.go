package bootstrap

import (
	"fmt"

	"cards_service/contact-service/config"
	"cards_service/contact-service/internal/consumer"
	"cards_service/contact-service/internal/services/processorService"
)

func InitContactInfoUpsertConsumer(
	cfg *config.Config,
	contactInfoProcessor *processorService.ContactInfoProcessor,
) *consumer.ContactInfoUpsertConsumer {

	kafkaBrokers := []string{
		fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port),
	}

	return consumer.NewContactInfoUpsertConsumer(
		contactInfoProcessor,
		kafkaBrokers,
		cfg.Kafka.ContactInfoUpsertTopicName,
	)
}
