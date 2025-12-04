package models

import (
	"time"

	"gorm.io/gorm"
)

type Receipt struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	UserID             *uint          `gorm:"index" json:"user_id"`
	ImagePath          string         `gorm:"size:1024;not null" json:"image_path"`
	StorageObjectName  string         `gorm:"size:1024;index" json:"storage_object_name"`
	RawText            *string        `gorm:"type:text" json:"raw_text"`
	ParsedJSON         *string        `gorm:"type:jsonb" json:"parsed_json"`
	Merchant           *string        `gorm:"size:255;index" json:"merchant"`
	TransactionDate    *time.Time     `gorm:"index" json:"transaction_date"`
	TotalAmount        *int64         `json:"total_amount"`
	PredictedCategory  *string        `gorm:"size:128;index" json:"predicted_category"`
	CategoryConfidence *float64       `json:"category_confidence"`
	ProcessedAt        *time.Time     `json:"processed_at"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}
