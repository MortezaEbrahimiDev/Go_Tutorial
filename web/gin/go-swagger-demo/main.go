package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	docs "go-swagger-demo/docs" // 👈 مسیر داکیومنت‌ها (named import so we can modify runtime fields)
)

// @title go swagger demo api
// @version 1.0
// @description simple api with swagger and gin
// @host localhost:8087
// @basePath /
func main() {
	router := gin.Default()

	// Update the generated docs host to match the server port we're running on
	docs.SwaggerInfo.Host = "localhost:8088"

	// Swagger route - explicitly point the swagger UI to the generated JSON
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("http://localhost:8088/swagger/doc.json")))

	// Simple API
	// @Summary Greet user
	// @Description Returns a greeting message
	// @Produce json
	// @Param name query string true "User name"
	// @Success 200 {object} map[string]string
	// @Router /hello [get]
	router.GET("/hello", func(ctx *gin.Context) {
		name := ctx.Query("name")
		if name == "" {
			name = "Guest"
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "Hello " + name,
		})
	})

	router.Run(":8088")
}
