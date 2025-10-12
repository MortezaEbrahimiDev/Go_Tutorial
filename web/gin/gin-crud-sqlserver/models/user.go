package models

type User struct {
	ID        int64  `db:"Id" json:"id"`
	FirstName string `db:"FirstName" json:"first_name"`
	LastName  string `db:"LastName" json:"last_name"`
	Email     string `db:"Email" json:"email"`
}
