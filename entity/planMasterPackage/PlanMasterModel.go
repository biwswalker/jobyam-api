package planMasterPackage

import (
	"job-connect-api/entity/users"

	"time"

	"github.com/google/uuid"
)

// PlanMaster represents the structure of a plan master entity
type PlanMasterModel struct {
	ID               uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"` // รหัสของแผน
	MapUserJobId     uuid.UUID       `gorm:"type:uuid;not null" json:"mapUserJobId"`
	TemplateMasterID uuid.UUID       `gorm:"type:uuid;not null" json:"templateMasterID"` // รหัสของ Template Master
	Name             string          `gorm:"type:varchar(255);not null" json:"name"`     // ชื่อแผน
	Detail           string          `gorm:"type:text;not null" json:"detail"`           // รายละเอียด
	DetailDate       *time.Time      `gorm:"null" json:"detailDate"`                     // วันที่ของรายละเอียด
	AttractFileDate  *time.Time      `gorm:"null" json:"attractFileDate"`                // วันที่ของไฟล์แนบ
	Status           bool            `gorm:"default:false" json:"status"`                // สถานะ (true/false)
	Active           bool            `gorm:"default:false" json:"active"`                // สถานะการใช้งาน
	SID              string          `gorm:"type:varchar(255);not null" json:"sid"`      // รหัส SID
	SubDetail        string          `gorm:"type:text" json:"subDetail"`                 // รายละเอียดเพิ่มเติม
	AttractFile      string          `gorm:"type:varchar(255)" json:"attractFile"`       // ไฟล์แนบ (URL)
	NameAttractFile  string          `gorm:"type:varchar(255)" json:"nameAttractFile"`   // ชื่อไฟล์แนบ
	FileDownload     string          `gorm:"type:varchar(255)" json:"fileDownload"`      // fileDownload
	Sequence         int             `gorm:"type:int;default:0" json:"sequence"`         // ลำดับ
	CreatedAt        time.Time       `gorm:"autoCreateTime" json:"createdAt"`            // เวลาที่สร้าง
	UpdatedAt        time.Time       `gorm:"autoUpdateTime" json:"updatedAt"`
	Templates        users.Templates `gorm:"-" json:"templates"`
}
