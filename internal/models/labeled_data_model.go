package models

import (
	"time"

	"gorm.io/gorm"
)

type LabeledData struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	ReceiptID  uint           `gorm:"index;not null" json:"receipt_id"`
	UserID     *uint          `gorm:"index" json:"user_id"`
	CategoryID *uint          `gorm:"index" json:"category_id"`
	Category   *string        `gorm:"size:128" json:"category"`
	Source     string         `gorm:"size:32;not null" json:"source"` // user/system
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
