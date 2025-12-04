package models

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"index;not null" json:"user_id"`
	ReceiptID  *uint          `gorm:"index" json:"receipt_id"`
	Amount     int64          `gorm:"not null" json:"amount"`
	Currency   string         `gorm:"size:10;default:'IDR'" json:"currency"`
	CategoryID *uint          `gorm:"index" json:"category_id"`
	Category   *string        `gorm:"size:128;index" json:"category"`
	Note       *string        `gorm:"type:text" json:"note"`
	OccurredAt time.Time      `gorm:"index" json:"occurred_at"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
