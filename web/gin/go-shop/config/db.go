package config

import (
	"fmt"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := "sqlserver://sa:My@Password123@localhost:1433?database=GoShopDb"

	db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("❌ Failed to connect to SQL Server" + err.Error())
	}
	DB = db

	fmt.Println("✅ Connected to SQL Server")

}
