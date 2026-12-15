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
	db, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения к БД импорта: %w", err)
	}

	storage := &PGStorage{db: db}
	if err := storage.initTables(); err != nil {
		db.Close()
		return nil, err
	}
	return storage, nil
}

func (s *PGStorage) initTables() error {
	const query = `
        CREATE TABLE IF NOT EXISTS imports (
            id BIGSERIAL PRIMARY KEY,
            name TEXT NOT NULL,
            phone TEXT NOT NULL,
            status TEXT NOT NULL DEFAULT 'PENDING',
            contact_id BIGINT,
            created_at TIMESTAMPTZ NOT NULL DEFAULT now()
        )`

	_, err := s.db.Exec(context.Background(), query)
	if err != nil {
		return fmt.Errorf("ошибка создания таблицы imports: %w", err)
	}
	return nil
}

func (s *PGStorage) Close() {
	s.db.Close()
}
