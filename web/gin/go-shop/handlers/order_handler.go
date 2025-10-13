package handlers

import (
	"go-shop/config"
	"go-shop/models"
	"go-shop/models/dtos"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreateOrder(c *gin.Context) {
	var order models.Order

	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to bind input to order"})
		return
	}

	config.DB.Create(&order)
	c.JSON(http.StatusOK, order)
}

func GetOrders(c *gin.Context) {
	var orders []models.Order

	pageStr := c.Query("page")
	pageSizeStr := c.Query("pageSize")
	searchKey := c.Query("searchKey")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to convert page"})
		return
	}
	if page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to convert pageSize"})
		return
	}
	if pageSize < 1 {
		pageSize = 10
	}

	query := config.DB.Model(&models.Order{}).
		Preload("Customer").
		Preload("Product").
		Joins("left join customers on customers.id=orders.customer_id").
		Joins("left join products on products.id=orders.product_id")

	if searchKey != "" {
		likeStr := "%" + searchKey + "%"
		query = query.Where("customers.name like ?", likeStr).Or("products.name like ?", likeStr)
	}
	var totalCount int64

	if err := query.Count(&totalCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "failed to fetch count of records" + err.Error()})
		return
	}

	query.Limit(pageSize).Offset((page - 1) * pageSize).Find(&orders)

	c.JSON(http.StatusOK, gin.H{
		"totalCount": totalCount,
		"data":       orders,
		"page":       page,
		"pageSize":   pageSize,
	})

}

func GetOrdersV2(c *gin.Context) {
	var result []dtos.OrderResponseDto
	var orders []models.Order
	pageStr := c.Query("page")
	pageSizeStr := c.Query("pageSize")
	searchKey := c.Query("searchKey")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to convert page"})
	}
	if page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to convert page siza"})
	}
	if pageSize < 1 {
		pageSize = 10
	}

	query := config.DB.Model(&models.Order{}).
		Preload("Customer").
		Preload("Product")

	if searchKey != "" {
		query = query.Joins("join products on orders.product_id=products.id").
			Joins("join customers on orders.customers_id=customers.id").
			Where("customers.name like ? or products.name like ?", "%"+searchKey+"%", "%"+searchKey+"%")
	}

	var totalCount int64

	query.Count(&totalCount)

	query.Limit(pageSize).Offset((page - 1) * pageSize).Find(&orders)

	// convert to response dto

	for _, o := range orders {
		result = append(result, dtos.OrderResponseDto{
			ID:           o.ID,
			CustomerName: o.Customer.Name,
			ProductName:  o.Product.Name,
			Quantity:     o.Quantity,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"totalCount": totalCount,
		"data":       result,
		"page":       page,
		"pageSize":   pageSize,
	})

}

func GetOrdersV3(c *gin.Context) {
	var result []dtos.OrderResponseDto
	pageStr := c.Query("page")
	pageSizeStr := c.Query("pageSize")
	searchKey := c.Query("searchKey")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to convert page"})
		return
	}
	if page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to convert page siza"})
		return
	}
	if pageSize < 1 {
		pageSize = 10
	}

	query := config.DB.Table("Orders").
		Select(`orders.id, customers.name AS customer_name, products.name AS product_name, orders.quantity`).
		Joins("LEFT JOIN customers ON customers.id = orders.customer_id").
		Joins("LEFT JOIN products ON products.id = orders.product_id")

	if searchKey != "" {
		query = query.Where(`customers.name LIKE ? OR products.name LIKE ?`, "%"+searchKey+"%", "%"+searchKey+"%")
	}

	var totalCount int64
	query.Count(&totalCount)

	if err := query.Limit(pageSize).Offset((page - 1) * pageSize).Scan(&result).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": err.Error})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"totalCount": totalCount,
		"data":       result,
		"page":       page,
		"pageSize":   pageSize,
	})

}
