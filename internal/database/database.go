package database

import (
	"exchange-rate-scraper/internal/models"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Init initializes the database connection and runs migrations
func Init(databaseURL string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(databaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	// Run migrations
	if err := db.AutoMigrate(&models.ExchangeRate{}); err != nil {
		log.Printf("Failed to run database migrations: %v", err)
		return nil, err
	}

	log.Println("Database initialized successfully")
	return db, nil
} 