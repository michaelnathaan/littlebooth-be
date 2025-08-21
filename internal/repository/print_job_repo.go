package repository

import (
	"booth_backend/internal/models"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PrintJobRepo struct{ db *gorm.DB }

func NewPrintJobRepo(db *gorm.DB) *PrintJobRepo { return &PrintJobRepo{db} }

func (r *PrintJobRepo) Create(ctx context.Context, pj *models.PrintJob) error {
	return r.db.WithContext(ctx).Create(pj).Error
}

func (r *PrintJobRepo) ListBySession(ctx context.Context, sessionID uuid.UUID) ([]models.PrintJob, error) {
	var list []models.PrintJob
	if err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).Order("created_at asc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *PrintJobRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).Model(&models.PrintJob{}).Where("id = ?", id).Update("status", status).Error
}
