package About

import (
	"time"

	"github.com/google/uuid"
)

type AboutModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	TitleTH   string    `gorm:"column:title_th"`
	TitleEN   string    `gorm:"column:title_en"`
	Date      time.Time `gorm:"column:date"`
	ImageURL  string    `gorm:"column:image_url"`
	ContentTH string    `gorm:"column:content_th;type:text"`
	ContentEN string    `gorm:"column:content_en;type:text"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
	TypeId    int       `gorm:"column:type_id"`
}
