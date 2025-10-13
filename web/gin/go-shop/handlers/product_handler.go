package handlers

import (
	"fmt"
	"go-shop/config"
	"go-shop/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreateProduct(c *gin.Context) {

	var product models.Product

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to bind data to product"})
		return
	}

	config.DB.Create(&product)
	c.JSON(http.StatusOK, product)
}

func GetProducts(c *gin.Context) {
	var products []models.Product

	searchKey := c.Query("searchKey")
	pageStr := c.Query("page")
	pageSizeStr := c.Query("pageSize")

	fmt.Println("search:" + searchKey)
	fmt.Println("page:" + pageStr)
	fmt.Println("size:" + pageSizeStr)

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to convert page to int"})
		return
	}
	if page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "failed to convert page size to int"})
		return
	}
	if pageSize < 1 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	query := config.DB.Model(&models.Product{})

	if searchKey != "" {
		query = query.Where(" name like ?", "%"+searchKey+"%")
	}

	var totalCount int64
	if err := query.Count(&totalCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "failed to count products"})
		return
	}

	fmt.Print(&query)
	if err := query.Limit(pageSize).Offset(offset).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"err": "failed to fetch products"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"totalCount": totalCount,
		"data":       products,
		"page":       page,
		"pageSize":   pageSize,
	})

}

func DeleteProduct(c *gin.Context) {

	id := c.Param("id")
	config.DB.Delete(&models.Product{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "product deleted"})

}
