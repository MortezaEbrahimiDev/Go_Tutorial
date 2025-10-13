package main

import (
	"go-shop/config"
	"go-shop/models"
	"go-shop/routes"
)

func main() {
	config.Connect()

	config.DB.AutoMigrate(&models.Customer{},&models.Product{},&models.Order{})

	r := routes.SetupRouter()
	r.Run(":7070")
}
