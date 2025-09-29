package jobs

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq" // Import pq for PostgreSQL array support
)

type Job struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`       // รหัสของงาน
	Title               string    `gorm:"type:varchar(255)" json:"title"`       // หัวเรื่อง
	TitleMedia          string    `gorm:"type:varchar(255)" json:"titleMedia"`  // ภาพหรือวิดิโอ
	JobOwner            string    `gorm:"type:varchar(255)" json:"jobOwner"`    // เจ้าของงาน
	Score               string    `gorm:"type:varchar(255)" json:"score"`       // คะแนน
	SalaryStart         string    `gorm:"type:varchar(255)" json:"salaryStart"` // เงินเดือนเริ่มต้น
	SalaryEnd           string    `gorm:"type:varchar(255)" json:"salaryEnd"`   // เงินเดือนสิ้นสุด
	StartDate           string    `gorm:"type:varchar(255)" json:"startDate"`   // วันที่เริ่มต้นทำงาน
	EndDate             string    `gorm:"type:varchar(255)" json:"endDate"`     // วันที่สิ้นสุดทำงาน
	TimeStart           string    `gorm:"type:varchar(255)" json:"timeStart"`   // เวลาที่เริ่มต้นทำงาน
	TimeEnd             string    `gorm:"type:varchar(255)" json:"timeEnd"`     // เวลาที่สิ้นสุดทำงาน
	Description         string    `gorm:"type:text" json:"description"`         // รายละเอียดงาน
	Qualifications      string    `gorm:"type:text" json:"qualifications"`      // คุณสมบัติ
	Address             string    `gorm:"type:varchar(255)" json:"address"`     // สถานที่ทำงานกรณีเป็น JobOwner
	Location            string    `gorm:"type:varchar(255)" json:"location"`    // สถานที่ทำงานกรณีเป็น JobOwner
	Status              bool      `gorm:"type:bool" json:"status"`              // สถานะ
	CandidateCriteria   string    `gorm:"type:text" json:"candidateCriteria"`   // เกณฑ์การคัดเลือกผู้สมัคร
	CreatedAt           time.Time `gorm:"autoCreateTime" json:"createdAt"`      // วันที่สร้าง
	CreatedBy           string    `gorm:"type:varchar(255)" json:"createdBy"`   // ผู้สร้าง
	UpdatedAt           time.Time `gorm:"autoUpdateTime" json:"updatedAt"`      // วันที่แก้ไข
	UpdatedBy           string    `gorm:"type:varchar(255)" json:"updatedBy"`   // ผู้แก้ไข
	CompanyID           uuid.UUID `gorm:"type:uuid" json:"companyID"`           // รหัสของบริษัท
	JobTypeID           uuid.UUID `gorm:"type:uuid" json:"jobTypeID"`           // รหัสของประเภทงาน
	JobManpowerID       uuid.UUID `gorm:"type:uuid" json:"jobManpowerID"`
	Images              []Image   `gorm:"foreignKey:JobID" json:"images"`               // รูปภาพที่เกี่ยวข้อง
	Videos              []Video   `gorm:"foreignKey:JobID" json:"videos"`               // วิดีโอที่เกี่ยวข้อง
	Company             Company   `gorm:"foreignKey:CompanyID" json:"company"`          // บริษัทที่เกี่ยวข้อง
	JobType             JobType   `gorm:"foreignKey:JobTypeID" json:"jobType"`          // ประเภทงาน
	AcceptingPosition   uint      `gorm:"type:int" json:"acceptingPosition"`            // AcceptingPosition
	WorkingHoursPerWeek float64   `gorm:"type:decimal(5,2)" json:"workingHoursPerWeek"` // WorkingHoursPerWeek
}

type Image struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`     // รหัสรูป
	JobID     uuid.UUID `gorm:"type:uuid" json:"jobID"`             // รหัสงาน
	ImageURL  string    `gorm:"type:varchar(255)" json:"imageURL"`  // Path รูปภาพ
	ImageName string    `gorm:"type:varchar(255)" json:"imageName"` // ชื่อรูปภาพ
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`    // วันที่สร้าง
	CreatedBy string    `gorm:"type:varchar(255)" json:"createdBy"` // ผู้สร้าง
}

type Video struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`     // รหัสวิดีโอ
	JobID     uuid.UUID `gorm:"type:uuid" json:"jobID"`             // รหัสงาน
	VideoURL  string    `gorm:"type:varchar(255)" json:"videoURL"`  // Path วิดีโอ
	VideoName string    `gorm:"type:varchar(255)" json:"videoName"` // ชื่อวิดีโอ
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`    // วันที่สร้าง
	CreatedBy string    `gorm:"type:varchar(255)" json:"createdBy"` // ผู้สร้าง
}

type JobType struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`     // รหัสของประเภทงาน
	Name      string    `gorm:"type:varchar(255)" json:"name"`      // ชื่อประเภทงาน
	SubName   string    `gorm:"type:varchar(255)" json:"subName"`   // ชื่อประเภทงาน
	Status    bool      `gorm:"type:bool" json:"status"`            // สถานะ
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`    // วันที่สร้าง
	CreatedBy string    `gorm:"type:varchar(255)" json:"createdBy"` // ผู้สร้าง
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`    // วันที่แก้ไข
	UpdatedBy string    `gorm:"type:varchar(255)" json:"updatedBy"` // ผู้แก้ไข
}

type Company struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`     // รหัสของบริษัท
	Name      string    `gorm:"type:varchar(255)" json:"name"`      // ชื่อบริษัท
	Address   string    `gorm:"type:varchar(255)" json:"address"`   // ที่อยู่บริษัท
	Email     string    `gorm:"type:varchar(255)" json:"email"`     // อีเมลล์บริษัท
	Status    bool      `gorm:"type:bool" json:"status"`            // สถานะ
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`    // วันที่สร้าง
	CreatedBy string    `gorm:"type:varchar(255)" json:"createdBy"` // ผู้สร้าง
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`    // วันที่แก้ไข
	UpdatedBy string    `gorm:"type:varchar(255)" json:"updatedBy"` // ผู้แก้ไข
}

type ActivityJob struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`     // รหัสของบริษัท
	JobID        uuid.UUID `gorm:"type:uuid" json:"jobID"`             // รหัสงาน
	UserID       uuid.UUID `gorm:"type:uuid" json:"userID"`            // รหัสผู้สมัครงาน
	StaffID      uuid.UUID `gorm:"type:uuid" json:"staffID"`           // รหัสรับคนงาน
	PlanMasterID uuid.UUID `gorm:"type:uuid" json:"planMasterID"`      // รหัสงานแพลน
	Status       bool      `gorm:"type:bool" json:"status"`            // สถานะ
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createdAt"`    // วันที่สร้าง
	CreatedBy    string    `gorm:"type:varchar(255)" json:"createdBy"` // ผู้สร้าง
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updatedAt"`    // วันที่แก้ไข
	UpdatedBy    string    `gorm:"type:varchar(255)" json:"updatedBy"` // ผู้แก้ไข
}

type TemplateMaster struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`     // Template ID
	PlanName   string         `gorm:"type:varchar(255)" json:"planName"`  // Plan Name
	PlanDetail string         `gorm:"type:text" json:"planDetail"`        // Plan Details
	JobType    pq.StringArray `gorm:"type:text[]" json:"jobType"`         // Job Types (array of strings)
	Sequence   uint           `gorm:"type:int" json:"sequence"`           // Sequence
	Status     bool           `gorm:"type:bool" json:"status"`            // สถานะ
	CreatedAt  time.Time      `gorm:"autoCreateTime" json:"createdAt"`    // Created At
	CreatedBy  string         `gorm:"type:varchar(255)" json:"createdBy"` // Created By
	UpdatedAt  time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`    // Updated At
	UpdatedBy  string         `gorm:"type:varchar(255)" json:"updatedBy"` // Updated By
}

type JobDocumentRequest struct {
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description"`
	SampleDoc     string `json:"sampleDoc"`
	FormTemplates string `json:"formTemplates"`
	FileDownload  string `json:"fileDownload"`
	Seq           *int   `json:"seq"`
}

type JobDocument struct {
	ID            int64  `gorm:"primaryKey;autoIncrement;column:id" json:"id"`         // Primary key with auto-increment
	Seq           *int   `gorm:"column:seq" json:"seq"`                                // Sequence number (nullable)
	Name          string `gorm:"column:name;type:varchar(255);not null" json:"name"`   // Document name
	Description   string `gorm:"column:discription;type:text" json:"description"`      // Document description
	SampleDoc     string `gorm:"column:sample_doc;type:text" json:"sampleDoc"`         // Sample document path/URL
	FormTemplates string `gorm:"column:form_templates;type:text" json:"formTemplates"` // Form templates path/URL
	FileDownload  string `gorm:"column:file_download;type:text" json:"fileDownload"`   // File download path/URL
}

// TableName specifies the table name for the JobDocument model
func (JobDocument) TableName() string {
	return "job_document"
}

type PlanMaster struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`       // รหัสของบริษัท
	JobID            uuid.UUID `gorm:"type:uuid" json:"jobID"`               // รหัสงาน
	UserID           uuid.UUID `gorm:"type:uuid" json:"userID"`              // รหัสผู้ใช้งาน
	TemplateMasterID uuid.UUID `gorm:"type:uuid" json:"templateMasterID"`    // รหัสของ TemplateMaster
	Detail           string    `gorm:"type:text" json:"detail"`              // รายละเอียด
	Status           bool      `gorm:"type:bool" json:"status"`              //
	Active           bool      `gorm:"type:bool" json:"active"`              // สถานะ
	SID              string    `gorm:"type:varchar(255)" json:"sid"`         // รหัสย่อย
	SubDetail        string    `gorm:"type:text" json:"subDetail"`           // รายละเอียดเพิ่มเติม
	AttractFile      string    `gorm:"type:varchar(255)" json:"attractFile"` // File Path
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"createdAt"`      // วันที่สร้าง
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updatedAt"`      // วันที่แก้ไข
}
type JobManpower struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`          // รหัสของงาน
	Name           string    `gorm:"type:varchar(255)" json:"name"`           // ชื่อ
	Detail         string    `gorm:"type:text" json:"detail"`                 // รายละเอียด
	Contract       string    `gorm:"type:varchar(255)" json:"contract"`       // ชื่อผู้ติดต่อ
	ContractNumber string    `gorm:"type:varchar(255)" json:"contractNumber"` // เบอร์ติดต่อ
	Certificate    string    `gorm:"type:varchar(255)" json:"certificate"`    // Path file
	Address        string    `gorm:"type:varchar(255)" json:"address"`        // ที่อยู่
	Location       string    `gorm:"type:varchar(255)" json:"location"`       // Google map
	Status         bool      `gorm:"type:bool" json:"status"`                 // สถานะ
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"createdAt"`         // วันที่สร้าง
	CreatedBy      string    `gorm:"type:varchar(255)" json:"createdBy"`      // ผู้สร้าง
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updatedAt"`         // วันที่แก้ไข
	UpdatedBy      string    `gorm:"type:varchar(255)" json:"updatedBy"`      // ผู้แก้ไข
}
