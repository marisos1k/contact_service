package bootstrap

import (
	"fmt"
	"log"
	"net/url"

	"cards_service/contact-service/config"
	"cards_service/contact-service/internal/cardimport/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGStorage {
	db := cfg.Database
	connection := url.URL{
		Scheme: "postgres",
		Host:   fmt.Sprintf("%s:%d", db.Host, db.Port),
		User:   url.UserPassword(db.Username, db.Password),
		Path:   "/import",
	}
	if db.SSLMode != "" {
		connection.RawQuery = "sslmode=" + url.QueryEscape(db.SSLMode)
	}

	storage, err := pgstorage.NewPGStorage(connection.String())
	if err != nil {
		log.Panicf("Ошибка инициализации БД импорта: %v", err)
	}
	return storage
}
