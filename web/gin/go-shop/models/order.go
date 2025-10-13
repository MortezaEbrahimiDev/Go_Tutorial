package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model

	CustomerId uint
	ProductId  uint
	Quantity   int
	Customer   Customer
	Product    Product
}
