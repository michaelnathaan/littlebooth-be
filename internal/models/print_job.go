package models

import (
	"time"

	"github.com/google/uuid"
)

type PrintJob struct {
	ID          uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SessionID   uuid.UUID  `gorm:"column:session_id;type:uuid;not null"`
	Copies      int        `gorm:"column:copies;not null;default:1"`
	Status      string     `gorm:"column:status;not null"` // queued, printing, done, failed
	PrinterName *string    `gorm:"column:printer_name"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime"`
	ProcessedAt *time.Time `gorm:"column:processed_at"`
}

func (PrintJob) TableName() string { return "print_jobs" }
