package importService

import (
	"fmt"
	"math/rand/v2"

	"cards_service/contact-service/internal/models"
)

func recognize() models.Contact {
	names := []string{"Анна Смирнова", "Иван Орлов", "Вера Соколова", "Пётр Волков"}
	phone := fmt.Sprintf("79%09d", rand.IntN(1_000_000_000))
	return models.Contact{
		Name:  names[rand.IntN(len(names))],
		Phone: phone,
		Email: phone + "@example.com",
	}
}
