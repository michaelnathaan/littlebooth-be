package models

import (
	"github.com/google/uuid"
)

type Frame struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name       string    `gorm:"column:name;not null"`
	LayoutJSON []byte    `gorm:"column:layout_json;type:json;not null"`
	PreviewURL *string   `gorm:"column:preview_url"`
	ShotsCount int       `gorm:"column:shots_count;not null"`
}

func (Frame) TableName() string { return "frames" }
