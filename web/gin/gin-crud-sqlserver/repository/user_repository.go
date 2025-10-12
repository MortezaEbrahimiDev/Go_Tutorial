package repository

import (
	"gin-crud-sqlserver/config"
	"gin-crud-sqlserver/models"
)

func GetAllUsers() ([]models.User, error) {
	var users []models.User
	err := config.DB.Select(&users, "SELECT * FROM Users")
	return users, err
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
