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
	contactService := bootstrap.InitContactService(contactStorage, cfg)
	contactInfoProcessor := bootstrap.InitContactInfoProcessor(contactService)
	contactInfoUpsertConsumer := bootstrap.InitContactInfoUpsertConsumer(cfg, contactInfoProcessor)
	contactAPI := bootstrap.InitContactServiceAPI(contactService)
	bootstrap.AppRun(contactAPI, contactInfoUpsertConsumer)

}
