package repository

import (
	"context"
	"time"

	"booth_backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SessionRepo struct{ db *gorm.DB }

func NewSessionRepo(db *gorm.DB) *SessionRepo { return &SessionRepo{db} }

func (r *SessionRepo) Create(ctx context.Context, s *models.Session) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *SessionRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Session, error) {
	var s models.Session
	if err := r.db.WithContext(ctx).First(&s, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SessionRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).Model(&models.Session{}).Where("id = ?", id).Update("status", status).Error
}

func (r *SessionRepo) SetPaid(ctx context.Context, id uuid.UUID, t time.Time) error {
	return r.db.WithContext(ctx).Model(&models.Session{}).Where("id = ?", id).Updates(map[string]any{"status": "paid", "paid_at": t}).Error
}

func (r *SessionRepo) SetSoftcopy(ctx context.Context, id uuid.UUID, url string, ended *time.Time) error {
	return r.db.WithContext(ctx).Model(&models.Session{}).Where("id = ?", id).Updates(map[string]any{"softcopy_url": url, "status": "completed", "ended_at": ended}).Error
}
