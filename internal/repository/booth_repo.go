package repository

import (
	"booth_backend/internal/models"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BoothRepo struct{ db *gorm.DB }

func NewBoothRepo(db *gorm.DB) *BoothRepo { return &BoothRepo{db} }

func (r *BoothRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Booth, error) {
	var b models.Booth
	if err := r.db.WithContext(ctx).First(&b, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BoothRepo) GetByDeviceKey(ctx context.Context, key string) (*models.Booth, error) {
	var b models.Booth
	if err := r.db.WithContext(ctx).First(&b, "device_key = ?", key).Error; err != nil {
		return nil, err
	}
	return &b, nil
}
