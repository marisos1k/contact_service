package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connString string) (*PGStorage, error) {

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("Ошибка парсинга конфига: %w", err)
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("Ошибка подключения: %w", err)
	}

	storage := &PGStorage{
		db: db,
	}

	err = storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil

}

// по сути метод PGStorage, с помощью которого мы создаем таблицу
func (s *PGStorage) initTables() error {

	sql := fmt.Sprintf(`
        CREATE TABLE IF NOT EXISTS %s (
            %s BIGSERIAL PRIMARY KEY,
            %s VARCHAR(150) NOT NULL,
            %s VARCHAR(30) UNIQUE NOT NULL,
            %s VARCHAR(255) NOT NULL DEFAULT '',
            %s VARCHAR(150) NOT NULL DEFAULT '',
            %s VARCHAR(150) NOT NULL DEFAULT ''
        )`,
		tableName,
		idColumnName,
		nameColumnName,
		phoneColumnName,
		emailColumnName,
		companyColumnName,
		positionColumnName,
	)

	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return fmt.Errorf(
			"не получилось создать таблицу: %w", err,
		)
	}

	return nil
}
