package models

import (
	"time"

	"github.com/google/uuid"
)

type Shot struct {
	ID            uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SessionID     uuid.UUID `gorm:"column:session_id;type:uuid;not null"`
	ShotIndex     int       `gorm:"column:shot_index;not null"`
	FinalAssetURL *string   `gorm:"column:final_asset_url"`
	OriginalURL   *string   `gorm:"column:original_url"`
	RetakesCount  int       `gorm:"column:retakes_count;not null;default:0"`
	VideoClipURL  *string   `gorm:"column:video_clip_url"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (Shot) TableName() string { return "shots" }
