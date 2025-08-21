package repository

import (
	"context"

	"booth_backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShotRepo struct{ db *gorm.DB }

func NewShotRepo(db *gorm.DB) *ShotRepo { return &ShotRepo{db} }

func (r *ShotRepo) UpsertOriginal(ctx context.Context, sessionID uuid.UUID, idx int, url string) error {
	sql := `
		INSERT INTO shots (session_id, shot_index, original_url)
		VALUES (?, ?, ?)
		ON CONFLICT (session_id, shot_index)
		DO UPDATE SET original_url = EXCLUDED.original_url,
		retakes_count = shots.retakes_count + 1
	`
	return r.db.WithContext(ctx).Exec(sql, sessionID, idx, url).Error
}

func (r *ShotRepo) CountBySession(ctx context.Context, sessionID uuid.UUID) (int64, error) {
	var n int64
	if err := r.db.WithContext(ctx).Model(&models.Shot{}).Where("session_id = ? AND original_url IS NOT NULL", sessionID).Count(&n).Error; err != nil {
		return 0, err
	}
	return n, nil
}
