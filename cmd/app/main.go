package main

import (
	"fmt"
	"os"

	"cards_service/contact-service/config"
	"cards_service/contact-service/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("Ошибка при получении конфига, %v", err))

	}
	contactStorage := bootstrap.InitPGStorage(cfg)
	contactCache := bootstrap.InitRedisCache(cfg)
	contactService := bootstrap.InitContactService(contactStorage, contactCache, cfg)
	contactAPI := bootstrap.InitContactServiceAPI(contactService)
	if os.Getenv("BOOK_ONLY") == "1" {
		bootstrap.AppRun(contactAPI, nil)
		return
	}
	contactProducer := bootstrap.InitContactProducer(cfg)
	defer contactProducer.Close()
	contactInfoProcessor := bootstrap.InitContactInfoProcessor(contactService, contactProducer)
	contactInfoUpsertConsumer := bootstrap.InitContactInfoUpsertConsumer(cfg, contactInfoProcessor)
	bootstrap.AppRun(contactAPI, contactInfoUpsertConsumer)

}
