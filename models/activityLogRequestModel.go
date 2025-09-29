package models

import (
	"time"

	"github.com/google/uuid"
)

type ActivityLogRequestModel struct {
	ID           uuid.UUID `json:"id"`
	ActivityDate string    `json:"activityDate" binding:"required"` // วันที่ของกิจกรรม (รูปแบบ YYYY-MM-DD)
	Category     int       `json:"category" binding:"required"`     // ประเภทของกิจกรรม (เช่น register, activity, waitJobs, view)
	Count        int       `json:"count"`                           // จำนวนกิจกรรมในวันนั้น
	CreatedAt    time.Time `json:"createdAt"`                       // วันที่และเวลาที่สร้างกิจกรรม
	UpdatedAt    time.Time `json:"updatedAt"`                       // วันที่และเวลาที่อัปเดตกิจกรรมล่าสุด
}
