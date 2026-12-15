package producer

import (
	"context"
	"errors"

	"cards_service/contact-service/internal/models"

	"github.com/segmentio/kafka-go"
)

type testService struct{ err error }

func (s testService) CreateContact(_ context.Context, c *models.Contact) (int64, error) {
	if c.Name != "Иван" || c.Phone != "79991234567" {
		return 0, errors.New("не прочитаны поля контакта")
	}
	return 42, s.err
}

type testWriter struct {
	messages []kafka.Message
	err      error
}

func (w *testWriter) WriteMessages(_ context.Context, msgs ...kafka.Message) error {
	w.messages = append(w.messages, msgs...)
	return w.err
}
func (w *testWriter) Close() error {
	return nil
}
