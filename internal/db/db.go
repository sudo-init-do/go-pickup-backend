package db

import (
	"fmt"
	"log"

	"go-pickup-backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ConnectPostgres connects to the PostgreSQL database and runs migrations.
func ConnectPostgres(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Connected to PostgreSQL successfully")

	// Run auto-migrations for all models
	if err := db.AutoMigrate(
		&models.User{},
		&models.Resource{},
		&models.Booking{},
		&models.Wallet{},
		&models.Transaction{},
	); err != nil {
		return nil, fmt.Errorf("auto migration failed: %w", err)
	}

	log.Println("Database migrated successfully")
	return db, nil
}

// Close gracefully closes the database connection.
func Close(db *gorm.DB) {
	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("failed to get database connection: %v", err)
		return
	}

	if err := sqlDB.Close(); err != nil {
		log.Printf("failed to close database connection: %v", err)
		return
	}

	log.Println("Database connection closed")
}
