package models

import "errors"

var ErrImportNotFound = errors.New("импорт не найден")

const (
	Pending   = "PENDING"
	Completed = "COMPLETED"
	Duplicate = "DUPLICATE"
	Failed    = "FAILED"
)

type CardImport struct {
	ID        int64
	Name      string
	Phone     string
	Status    string
	ContactID int64
}
