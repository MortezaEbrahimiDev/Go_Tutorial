package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type NameRequest struct {
	Name string `json:"name" binding:"required"`
}

type MessageResponse struct {
	Msg string `json:"msg"`
}

func main() {
	router :=
		gin.Default()

	router.POST("/hello", func(ctx *gin.Context) {
		var req NameRequest

		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
			return
		}

		resp := MessageResponse{
			Msg: "Hello " + req.Name,
		}

		ctx.JSON(http.StatusOK, resp)
	})

	router.Run(":8080")
}
