package repository

import (
	"booth_backend/internal/models"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FrameRepo struct{ db *gorm.DB }

func NewFrameRepo(db *gorm.DB) *FrameRepo { return &FrameRepo{db} }

func (r *FrameRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Frame, error) {
	var f models.Frame
	if err := r.db.WithContext(ctx).First(&f, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}
