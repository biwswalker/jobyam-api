package notificationPackage

import (
	"time"

	"github.com/google/uuid"
)

// Notification represents the structure of a notification entity
type NotificationModel struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`              // รหัสของข้อความ
	UserID       uuid.UUID `gorm:"type:uuid;not null" json:"userID"`            // สิทธิผู้ใช้งาน สำหรับแจ้งเตือนแอป
	PlanMasterID uuid.UUID `gorm:"type:uuid;not null" json:"planMasterID"`      // สำหรับแจ้งเตือนงาน
	CompanyID    uuid.UUID `gorm:"type:uuid;not null" json:"companyID"`         // รหัสบริษัท
	Title        string    `gorm:"type:varchar(255);not null" json:"title"`     // หัวข้อ
	Message      string    `gorm:"type:text;not null" json:"message"`           // ข้อความ
	Type         string    `gorm:"type:varchar(50);not null" json:"type"`       // ประเภท (แจ้งเตือนงาน, แจ้งเตือนแอป)
	IsRead       bool      `gorm:"default:false" json:"isRead"`                 // อ่าน/ไม่อ่าน
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createdAt"`             // เวลาที่สร้าง
	CreatedBy    string    `gorm:"type:varchar(255);not null" json:"createdBy"` // ผู้สร้าง
}
