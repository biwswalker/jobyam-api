package other

import (
	"time"

	"github.com/google/uuid"
)

type Other struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`     // รหัสของ Other
	Key       string    `gorm:"type:varchar(255)" json:"key"`       // คีย์
	Value     string    `gorm:"type:varchar(255)" json:"value"`     // ค่า
	Status    bool      `gorm:"type:bool" json:"status"`            // สถานะ
	Type      string    `gorm:"type:varchar(255)" json:"type"`      // ประเภท
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`    // วันที่สร้าง
	CreatedBy string    `gorm:"type:varchar(255)" json:"createdBy"` // ผู้สร้าง
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`    // วันที่แก้ไข
	UpdatedBy string    `gorm:"type:varchar(255)" json:"updatedBy"` // ผู้แก้ไข
}
