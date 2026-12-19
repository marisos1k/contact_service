package recognition

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"cards_service/contact-service/internal/models"
)

const MaxSize = 10 << 20

var ErrPhoto = errors.New("Проверьте фото (JPG или PNG до 10 МБ и 25 Мп)")
var ErrService = errors.New("Сервис распознавания недоступен")

func Read(ctx context.Context, data []byte) (models.Contact, error) {
	var contact models.Contact
	if len(data) == 0 || len(data) > MaxSize {
		return contact, ErrPhoto
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:8090/recognize", bytes.NewReader(data))
	if err != nil {
		return contact, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return contact, ErrService
	}
	defer resp.Body.Close()
	if resp.StatusCode == 422 {
		return contact, ErrPhoto
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&contact) != nil {
		return contact, ErrService
	}
	return contact, nil
}
