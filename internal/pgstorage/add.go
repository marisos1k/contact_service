package pgstorage

import (
	"context"
	"fmt"

	"cards_service/contact-service/internal/models"
)

func (s *PGStorage) CreateContact(
	ctx context.Context,
	contact *models.Contact,
) (int64, error) {

	query := `
        INSERT INTO contacts (
            name,
            phone,
            email,
            company,
            position
        )
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id
    `

	var id int64

	err := s.db.QueryRow(
		ctx,
		query,
		contact.Name,
		contact.Phone,
		contact.Email,
		contact.Company,
		contact.Position,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf(
			"ошибка создания контакта: %w", err,
		)
	}

	return id, nil
}
