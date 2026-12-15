package contactService

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"cards_service/contact-service/internal/models"
)

func (s *ContactService) validateContact(
	contact *models.Contact,
) error {

	if contact == nil {
		return errors.New("контакт отсутствует")
	}

	nameLen := utf8.RuneCountInString(
		strings.TrimSpace(contact.Name),
	)

	if nameLen < s.minNameLen || nameLen > s.maxNameLen {
		return fmt.Errorf(
			"длина имени должна быть от %d до %d символов",
			s.minNameLen,
			s.maxNameLen,
		)
	}

	if strings.TrimSpace(contact.Phone) == "" {
		return errors.New("номер телефона обязателен")
	}

	if contact.Email != "" {
		if _, err := mail.ParseAddress(contact.Email); err != nil {
			return errors.New("некорректный email")
		}
	}

	return nil
}
