package models

import (
	"time"

	"github.com/google/uuid"
)

type Payment struct {
	ID        uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SessionID uuid.UUID  `gorm:"column:session_id;type:uuid;not null"`
	Provider  string     `gorm:"column:provider;not null"` // Xendit/QRIS
	InvoiceID string     `gorm:"column:invoice_id;unique;not null"`
	Amount    float64    `gorm:"column:amount;type:decimal(12,2);not null"`
	Status    string     `gorm:"column:status;not null"` // pending, paid, settled, expired
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime"`
	SettledAt *time.Time `gorm:"column:settled_at"`
}

func (Payment) TableName() string { return "payments" }
