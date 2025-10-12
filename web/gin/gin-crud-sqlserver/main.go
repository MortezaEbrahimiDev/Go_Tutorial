package main

import (
	"gin-crud-sqlserver/config"
	"gin-crud-sqlserver/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.Connect()

	r := gin.Default()
	routes.SetupRoutes(r)

	r.Run(":8087")
}
