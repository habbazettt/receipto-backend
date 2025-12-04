package models

import (
	"time"

	"gorm.io/gorm"
)

type SavingsGoal struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	UserID        uint           `gorm:"index;not null" json:"user_id"`
	Name          string         `gorm:"size:255;not null" json:"name"`
	TargetAmount  int64          `gorm:"not null" json:"target_amount"`
	CurrentAmount int64          `gorm:"not null;default:0" json:"current_amount"`
	TargetDate    *time.Time     `json:"target_date"`
	IsActive      bool           `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
