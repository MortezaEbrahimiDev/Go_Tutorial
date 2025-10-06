package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router :=
		gin.Default()

	router.GET("/sayHello/:name", func(ctx *gin.Context) {
		name := ctx.Param("name")
		message := "Hello " + name

		ctx.JSON(http.StatusOK, gin.H{
			"msg": message,
		})
	})

	router.GET("/SayBy/:name", func(ctx *gin.Context) {
		name := ctx.Param("name")
		message := "By " + name
		ctx.JSON(http.StatusOK, gin.H{
			"msg": message,
		})
	})
	router.Run(":8080")
}
