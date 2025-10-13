package routes

import (
	"go-shop/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	r := gin.Default()

	/// customer routes
	r.POST("/customers", handlers.CreateCustmer)
	r.GET("/customers", handlers.GetCustomers)
	r.GET("/customer/:id", handlers.GetCustomer)
	r.PUT("/customer/:id", handlers.UpdateCustomer)
	r.DELETE("/customer/:id", handlers.DeleteCustomer)

	r.GET("/products", handlers.GetProducts)
	r.POST("/products", handlers.CreateProduct)
	r.DELETE("/products/:id", handlers.DeleteProduct)

	r.GET("/orders", handlers.GetOrders)
	r.GET("/v2/orders", handlers.GetOrdersV2)
	r.GET("/v3/orders", handlers.GetOrdersV3)
	r.POST("/orders", handlers.CreateOrder)

	return r
}
