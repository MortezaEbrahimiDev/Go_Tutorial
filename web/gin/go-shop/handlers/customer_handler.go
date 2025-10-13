package handlers

import (
	"go-shop/config"
	"go-shop/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// create customer
func CreateCustmer(c *gin.Context) {
	var customer models.Customer

	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&customer)
	c.JSON(http.StatusOK, customer)
}

func GetCustomers(c *gin.Context) {
	var customers []models.Customer

	searchKey := c.Param("searchKey")
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("pageSize", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to load page value"})
		return
	}

	if page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to load page size"})
		return
	}
	if pageSize < 1 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	query := config.DB

	if searchKey != "" {
		query = query.Where("name like ? or email like ?", "%"+searchKey+"%", "%"+searchKey+"%")
	}

	if err := query.Limit(pageSize).Offset(offset).Find(&customers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch customers"})
		return
	}

	c.JSON(http.StatusOK, customers)

}

func GetCustomer(c *gin.Context) {

	id := c.Param("id")

	var customer models.Customer

	if err := config.DB.First(&customer, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch customer"})
		return
	}

	c.JSON(http.StatusOK, customer)
}

func UpdateCustomer(c *gin.Context) {
	id := c.Param("id")

	var customer models.Customer

	if err := config.DB.Find(&customer, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "customer not found"})
		return
	}

	var updated models.Customer

	if err := c.ShouldBindJSON(&updated); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed fo map input to customer"})
		return
	}
	config.DB.Model(&customer).Updates(&updated)

	c.JSON(http.StatusOK, customer)
}

func DeleteCustomer(c *gin.Context) {
	id := c.Param("id")

	var customer models.Customer
	if err := config.DB.Find(&customer, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "customer not found"})
		return
	}

	config.DB.Delete(customer, id)
	c.JSON(http.StatusOK, gin.H{"message": "customer deleted"})
}
