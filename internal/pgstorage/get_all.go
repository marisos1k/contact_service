package pgstorage

import (
	"context"
	"fmt"

	"cards_service/contact-service/internal/models"
)

func (s *PGStorage) GetContacts(
	ctx context.Context,
) ([]*models.Contact, error) {

	const query = `
        SELECT id, name, phone, email, company, position
        FROM contacts
        ORDER BY id
    `

	rows, err := s.db.Query(ctx, query)

	if err != nil {
		return nil, fmt.Errorf(
			"ошибка получения контактов: %w", err,
		)
	}

	var contacts []*models.Contact

	for rows.Next() {

		contact := &models.Contact{}

		err := rows.Scan(
			&contact.ID,
			&contact.Name,
			&contact.Phone,
			&contact.Email,
			&contact.Company,
			&contact.Position,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"ошибка чтения данных контакта: %w", err,
			)
		}

		contacts = append(contacts, contact)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"ошибка при обработке строк контактов: %w", err,
		)
	}

	return contacts, nil
}
