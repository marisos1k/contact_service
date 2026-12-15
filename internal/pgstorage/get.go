package pgstorage

import (
	"cards_service/contact-service/internal/models"
	"context"
	"fmt"
)

func (s *PGStorage) GetContactByID(
	ctx context.Context,
	id int64) (*models.Contact, error) {

	const query = `
        SELECT id, name, phone, email, company, position
        FROM contacts
        WHERE id = $1
    `
	var contact models.Contact

	//нам нужна всего одна строка(queryrow) +
	// scan записывает знач столбцов по переменным
	err := s.db.QueryRow(ctx, query, id).Scan(
		&contact.ID,
		&contact.Name,
		&contact.Phone,
		&contact.Email,
		&contact.Company,
		&contact.Position,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения контакта: %w", err,
		)
	}

	return &contact, nil

}
