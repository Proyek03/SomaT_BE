package database

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func SqlDBPooled(stringConnection string) *gorm.DB {
	if stringConnection == "" {
		log.Println("Warning: DB_CONNECTION string is empty. Using default localhost.")
		stringConnection = "root:@tcp(127.0.0.1:3306)/somat_db?charset=utf8mb4&parseTime=True&loc=Local"
	}

	db, err := gorm.Open(mysql.Open(stringConnection), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	if err != nil {
		log.Fatalf("Cannot connect to Database: %v", err)
	}

	fmt.Println("Database connection established successfully!")
	return db
}
