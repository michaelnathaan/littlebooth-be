package repository

import (
	"booth_backend/internal/models"
	"context"

	"gorm.io/gorm"
)

type PaymentRepo struct{ db *gorm.DB }

func NewPaymentRepo(db *gorm.DB) *PaymentRepo { return &PaymentRepo{db} }

func (r *PaymentRepo) Create(ctx context.Context, p *models.Payment) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *PaymentRepo) UpdateStatus(ctx context.Context, invoiceID string, status string) error {
	return r.db.WithContext(ctx).Model(&models.Payment{}).Where("invoice_id = ?", invoiceID).Update("status", status).Error
}

func (r *PaymentRepo) GetByInvoiceID(ctx context.Context, invoiceID string) (*models.Payment, error) {
	var p models.Payment
	if err := r.db.WithContext(ctx).First(&p, "invoice_id = ?", invoiceID).Error; err != nil {
		return nil, err
	}
	return &p, nil
}
