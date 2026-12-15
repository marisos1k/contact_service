package bootstrap

import (
	"fmt"

	"cards_service/contact-service/config"
	"cards_service/contact-service/internal/producer"
)

func InitContactProducer(cfg *config.Config) *producer.ContactProducer {
	broker := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	return producer.NewContactProducer(broker, cfg.Kafka.ContactInfoEventTopicName)
}
