package logs

import (
	"time"

	"github.com/google/uuid"
)

type LogStatus string

const (
	Success LogStatus = "Success"
	Failed  LogStatus = "Failed"
	Warning LogStatus = "Warning"
)

type AdminLogs struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Username     string    `gorm:"type:varchar(100);null" json:"username"`
	ActionType   string    `gorm:"type:varchar(50);not null" json:"actionType"`
	ActionDetail string    `gorm:"type:text" json:"actionDetail,omitempty"`
	IPAddress    string    `gorm:"type:inet" json:"ipAddress,omitempty"`
	Device       string    `gorm:"type:text" json:"device,omitempty"` // เปลี่ยนจาก varchar(50) เป็น text
	Status       LogStatus `gorm:"type:varchar(20);not null;default:'Success';check:status IN ('Success', 'Failed', 'Warning')" json:"status"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"createdAt"`
}
