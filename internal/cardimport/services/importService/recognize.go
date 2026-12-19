package importService

import (
	"cards_service/contact-service/internal/models"
	"cards_service/contact-service/internal/recognition"
	"context"
	"encoding/base64"
	"net/mail"
)

func recognize(ctx context.Context, image string) (models.Contact, error) {
	data, err := base64.StdEncoding.DecodeString(image)
	if err != nil {
		return models.Contact{}, recognition.ErrPhoto
	}
	c, err := recognition.Read(ctx, data)
	if err != nil {
		return c, err
	}
	if c.Name == "" || c.Phone == "" {
		return c, recognition.ErrPhoto
	}
	if c.Email != "" {
		if _, err := mail.ParseAddress(c.Email); err != nil {
			return c, recognition.ErrPhoto
		}
	}
	return c, nil
}
