package models

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID           uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	BoothID      uuid.UUID  `gorm:"column:booth_id;type:uuid;not null"`
	FrameID      uuid.UUID  `gorm:"column:frame_id;type:uuid;not null"`
	Status       string     `gorm:"column:status;not null"` // pending, paid, in_progress, completed
	TotalPrints  int        `gorm:"column:total_prints;not null;default:2"`
	ShotsPlanned int        `gorm:"column:shots_planned;not null"`
	RetakesUsed  int        `gorm:"column:retakes_used;not null;default:0"`
	QRPublicCode *string    `gorm:"column:qr_public_code;unique"`
	SoftcopyURL  *string    `gorm:"column:softcopy_url"`
	Price        float64    `gorm:"column:price;type:decimal(12,2);not null"`
	StartedAt    *time.Time `gorm:"column:started_at"`
	PaidAt       *time.Time `gorm:"column:paid_at"`
	EndedAt      *time.Time `gorm:"column:ended_at"`
}

func (Session) TableName() string { return "sessions" }
