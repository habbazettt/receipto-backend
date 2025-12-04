package repositories

import (
	"log"

	"github.com/habbazettt/receipto-backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewGormDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// AutoMigrate minimal models for dev
	if err := db.AutoMigrate(&models.User{}, &models.Receipt{}); err != nil {
		log.Printf("warning: automigrate error: %v", err)
	}

	return db, nil
}
