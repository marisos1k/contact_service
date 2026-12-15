package pgstorage

type Contact struct {
	ID       int64  `db:"id"`
	Name     string `db:"name"`
	Phone    string `db:"phone"`
	Email    string `db:"email"`
	Company  string `db:"company"`
	Position string `db:"position"`
}

const (
	tableName = "contacts"

	idColumnName       = "id"
	nameColumnName     = "name"
	phoneColumnName    = "phone"
	emailColumnName    = "email"
	companyColumnName  = "company"
	positionColumnName = "position"
)
