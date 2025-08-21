package models

import (
	"time"

	"github.com/google/uuid"
)

type Booth struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string    `gorm:"column:name;not null"`
	DeviceKey string    `gorm:"column:device_key;unique;not null"`
	Status    string    `gorm:"column:status;not null"`
	Location  *string   `gorm:"column:location"`
	Price      float64   `gorm:"column:price;type:decimal(12,2);not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (Booth) TableName() string { return "booths" }