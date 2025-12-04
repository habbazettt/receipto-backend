package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:128;uniqueIndex;not null" json:"name"`
	ParentID  *uint          `gorm:"index" json:"parent_id"`
	IsDefault bool           `gorm:"default:false" json:"is_default"`
	Meta      *string        `gorm:"type:jsonb" json:"meta"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
