package database

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"warehouse-management-system/models"
)

var DB *gorm.DB

func Connect() *gorm.DB {
	dsn := "host=localhost user=postgres password=root123 dbname=warehouse_management_system port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Could not connect to database: " + err.Error())
	}

	DB = db

	err = db.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.Product{},
	)
	if err != nil {
		panic("Migration failed: " + err.Error())
	}

	fmt.Println("Database connected successfully")
	return db
}
