package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Email        string         `gorm:"uniqueIndex;size:255;not null" json:"email"`
	PasswordHash *string        `gorm:"size:255" json:"-"`
	Name         *string        `gorm:"size:255" json:"name"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Receipt struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	UserID             *uint          `gorm:"index" json:"user_id"`
	ImagePath          string         `gorm:"size:1024;not null" json:"image_path"`
	RawText            *string        `gorm:"type:text" json:"raw_text"`
	ParsedJSON         *string        `gorm:"type:jsonb" json:"parsed_json"`
	PredictedCategory  *string        `gorm:"size:128;index" json:"predicted_category"`
	CategoryConfidence *float64       `gorm:"type:float" json:"category_confidence"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}