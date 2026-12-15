package main

import (
	"log"
	"os"

	"cards_service/contact-service/config"
	"cards_service/contact-service/internal/cardimport/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		log.Panicf("Ошибка при получении конфига: %v", err)
	}

	importStorage := bootstrap.InitPGStorage(cfg)
	defer importStorage.Close()

	contactClient := bootstrap.InitContactClient()
	defer contactClient.Close()

	importProducer := bootstrap.InitImportProducer(cfg)
	defer importProducer.Close()

	importService := bootstrap.InitImportService(importStorage, contactClient, importProducer)
	importProcessor := bootstrap.InitImportProcessor(importService)
	importConsumer := bootstrap.InitImportConsumer(cfg, importProcessor)
	importAPI := bootstrap.InitImportServiceAPI(importService)

	bootstrap.AppRun(importAPI, importConsumer)
}
