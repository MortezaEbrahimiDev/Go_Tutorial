package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.LoadHTMLGlob("templates/*")

	router.GET("/hello/:name", func(ctx *gin.Context) {
		name := ctx.Param("name")

		ctx.HTML(http.StatusOK, "index.html", gin.H{
			"Name": name,
		})
	})

	router.Run(":8080")
}
