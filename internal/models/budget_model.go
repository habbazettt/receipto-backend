package models

import (
	"time"

	"gorm.io/gorm"
)

type Budget struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"index;not null" json:"user_id"`
	CategoryID uint           `gorm:"index;not null" json:"category_id"`
	Amount     int64          `gorm:"not null" json:"amount"`
	Period     string         `gorm:"size:16;not null" json:"period"`
	StartDate  *time.Time     `json:"start_date"`
	EndDate    *time.Time     `json:"end_date"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
