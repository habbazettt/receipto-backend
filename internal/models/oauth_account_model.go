package models

import (
	"time"

	"gorm.io/gorm"
)

type OAuthAccount struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"index;not null" json:"user_id"`
	Provider   string         `gorm:"size:50;index;not null" json:"provider"`
	ProviderID string         `gorm:"size:255;index;not null" json:"provider_id"`
	Profile    *string        `gorm:"type:jsonb" json:"profile"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
