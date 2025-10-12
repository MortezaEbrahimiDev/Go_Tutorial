package config

import (
	"fmt"
	"log"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/jmoiron/sqlx"
)

var DB *sqlx.DB

func Connect() {
	connString := fmt.Sprintf("server=localhost;user id=sa;password=My@Password123;database=GinDb;encrypt=disable")

	fmt.Println(connString)

	var err error
	DB, err = sqlx.Connect("sqlserver", connString)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	fmt.Println("✅ Connected to SQL Server")
}
