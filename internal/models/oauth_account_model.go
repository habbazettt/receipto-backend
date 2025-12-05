package models

import "time"

type OAuthAccount struct {
	ID         string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID     string    `gorm:"type:uuid;index;not null" json:"user_id"`
	Provider   string    `gorm:"type:varchar(50);index;not null" json:"provider"`
	ProviderID string    `gorm:"type:varchar(255);index;not null" json:"provider_id"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
}
