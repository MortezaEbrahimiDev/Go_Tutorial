package routes

import (
	"gin-crud-sqlserver/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	userRoutes := r.Group("/api/users")
	{
		userRoutes.GET("/", handlers.GetUsers)
		userRoutes.GET("/:id", handlers.GetUser)
		userRoutes.POST("/", handlers.CreateUser)
		userRoutes.PUT("/", handlers.UpdateUser)
		userRoutes.DELETE("/:id", handlers.DeleteUser)
	}
}
