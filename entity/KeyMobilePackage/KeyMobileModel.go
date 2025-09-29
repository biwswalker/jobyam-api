package keyMobilePackage

import (
	"time"

	"github.com/google/uuid"
)

type KeyMobileModel struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`               // รหัสkีย์มือถือ
	UserID     uuid.UUID `gorm:"type:uuid;not null" json:"userID"`             // สิทธิผู้ใช้งาน สำหรับแจ้งเตือนแอป
	KeyAndroid string    `gorm:"type:varchar(255);not null" json:"keyAndroid"` // คีย์ Android
	KeyIOS     string    `gorm:"type:varchar(255);not null" json:"keyIOS"`     // คีย์ IOS
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"createdAt"`              // เวลาที่สร้าง
}
