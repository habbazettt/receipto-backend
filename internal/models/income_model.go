package models

import (
	"time"

	"gorm.io/gorm"
)

type Income struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"index;not null" json:"user_id"`
	Amount     int64          `gorm:"not null" json:"amount"`
	Source     *string        `gorm:"size:255" json:"source"`
	OccurredAt time.Time      `gorm:"index" json:"occurred_at"`
	Note       *string        `gorm:"type:text" json:"note"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
