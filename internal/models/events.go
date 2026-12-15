package models

type ContactCreateRequested struct {
	ImportID int64 `json:"import_id"`
	Contact
}

type ContactCreateCompleted struct {
	ImportID  int64  `json:"import_id"`
	ContactID int64  `json:"contact_id"`
	Status    string `json:"status"`
}
