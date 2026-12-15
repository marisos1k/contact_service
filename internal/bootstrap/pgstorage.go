package bootstrap

import (
	"fmt"
	"log"

	"cards_service/contact-service/config"
	"cards_service/contact-service/internal/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGStorage {
	connectionString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName)

	storage, err := pgstorage.NewPGStorage(connectionString)

	if err != nil {
		log.Panic(fmt.Sprintf("Ошибка инициализации БД, %v", err))
		panic(err)
	}

	return storage
}
