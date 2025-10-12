package repository

import (
	"fmt"
	"gin-crud-sqlserver/config"
	"gin-crud-sqlserver/models"
)

func GetAllUsers(firstName, lastName string, page, pageSize int) ([]models.User, int, error) {
	var users []models.User
	var totalCount int

	query := "Select * from Users where 1=1"

	countQuery := "select count(1) from users where 1=1"

	if firstName != "" {
		query += fmt.Sprintf(" And firstName like %%%s%%", firstName)
	}

	if lastName != "" {
		query += fmt.Sprintf(" And lastName like %%%s%%", lastName)
	}

	offset := (page - 1) * pageSize
	query += fmt.Sprintf(" Order by id offset %d rows fetch next %d row only", offset, pageSize)

	err := config.DB.Get(&totalCount, countQuery)
	if err != nil {
		return nil, 0, err
	}

	err = config.DB.Select(&users, query)
	if err != nil {
		return nil, 0, err
	}

	return users, totalCount, nil
}

func GetUserByID(id int64) (models.User, error) {
	var user models.User
	err := config.DB.Get(&user, "SELECT * FROM Users WHERE Id=@p1", id)
	return user, err
}

func CreateUser(user models.User) error {
	_, err := config.DB.Exec("INSERT INTO Users (FirstName, LastName, Email) VALUES (@p1, @p2, @p3)",
		user.FirstName, user.LastName, user.Email)
	return err
}

func UpdateUser(user models.User) error {
	_, err := config.DB.Exec("UPDATE Users SET FirstName=@p1, LastName=@p2, Email=@p3 WHERE Id=@p4",
		user.FirstName, user.LastName, user.Email, user.ID)
	return err
}

func DeleteUser(id int64) error {
	_, err := config.DB.Exec("DELETE FROM Users WHERE Id=@p1", id)
	return err
}
