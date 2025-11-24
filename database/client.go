package database

import (
	"auth-app/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(connectionString string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(connectionString), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
		panic("Cannot connect to DB")
	}
	log.Println("Connected to Database!")
	return db
}

func Migrate(db *gorm.DB) {
	db.AutoMigrate(&models.User{}, &models.Entry{})
	log.Println("Database Migration Completed!")
}
