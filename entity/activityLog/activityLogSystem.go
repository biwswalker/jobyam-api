package activityLog

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ActivityLogRequest โครงสร้างสำหรับรับข้อมูลจากผู้ใช้
type ActivityLogRequest struct {
	Id           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`          // ID ของกิจกรรม (Primary Key)
	ActivityDate time.Time `gorm:"column:activity_date" binding:"required"` // วันที่ของกิจกรรม (รูปแบบ YYYY-MM-DD)
	Category     int       `gorm:"column:category" binding:"required"`      // ประเภทของกิจกรรม (ตัวเลข)
	Count        int       `gorm:"column:count"`                            // จำนวนกิจกรรมในวันนั้น
	CreatedAt    time.Time `gorm:"column:created_at"`                       // วันที่และเวลาที่สร้างกิจกรรม
	UpdatedAt    time.Time `gorm:"column:updated_at"`                       // วันที่และเวลาที่อัปเดตกิจกรรมล่าสุด
}

// TableName ระบุชื่อตารางในฐานข้อมูล
func (ActivityLogRequest) TableName() string {
	return "activity_log_requests"
}

// BeforeCreate กำหนดค่า UUID อัตโนมัติก่อนการสร้างข้อมูล
func (log *ActivityLogRequest) BeforeCreate(tx *gorm.DB) (err error) {
	if log.Id == uuid.Nil {
		log.Id = uuid.New()
	}
	return
}
