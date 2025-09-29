package users

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`         // รหัสของผู้ใช้งาน
	Name           string         `gorm:"type:varchar(255)" json:"name"`          // ชื่อ-นามสกุล ผู้ใช้งาน
	UserName       string         `gorm:"type:varchar(255);" json:"UserName"`     // ชื่อผู้ใช้งาน
	Password       string         `gorm:"type:varchar(255)" json:"password"`      // รหัสผู้ใช้งาน
	Phone          string         `gorm:"type:varchar(20)" json:"phone"`          // เบอร์ผู้ใช้งาน
	BirthDay       time.Time      `gorm:"type:date" json:"birthDay"`              // วันเกิด
	Email          string         `gorm:"type:varchar(255);" json:"email"`        // อีเมลล์
	Address        string         `gorm:"type:varchar(255)" json:"address"`       // ที่อยู่
	ContactName    string         `gorm:"type:varchar(255)" json:"contactName"`   // ชื่อผูู้ติดต่อ
	ContactNumber  string         `gorm:"type:varchar(20)" json:"contactNumber"`  // เบอร์ผูู้ติดต่อ
	Relationship   string         `gorm:"type:varchar(20)" json:"relationship"`   // เบอร์ผูู้ติดต่อ
	RoleID         uuid.UUID      `gorm:"type:uuid" json:"roleID"`                // สิทธิผู้ใช้งาน
	Role           Role           `gorm:"foreignKey:RoleID" json:"Role"`          // สิทธิผู้ใช้งาน
	Status         bool           `gorm:"type:bool" json:"status"`                // สถานะ
	CompanyID      *string        `gorm:"type:varchar(255)" json:"companyID"`     // บริษัท
	ManpowerID     *string        `gorm:"type:varchar(255)" json:"manpowerID"`    // แรงงาน
	AgentKey       *string        `gorm:"type:varchar(255)" json:"agentKey"`      // รหัส Agent
	Notifications  []Notification `gorm:"foreignKey:UserID" json:"notifications"` // การแจ้งเตือน
	HasConsented   bool           `gorm:"type:bool"  json:"hasConsented"`         // Consent status
	AdvisorName    *string        `gorm:"type:varchar(255)" json:"advisorName"`   // ชื่อผู้แนะนำ
	AdvisorNumber  *string        `gorm:"type:varchar(11)" json:"advisorNumber"`  // เบอร์ผู้แนะนำ
	AdvisorPayment *bool          `gorm:"type:bool" json:"advisorPayment"`        // สถานะผู้แนะนำ
	CreatedAt      time.Time      `gorm:"autoCreateTime" json:"createdAt"`        // วันที่สร้าง
	CreatedBy      string         `gorm:"type:varchar(255)" json:"createdBy"`     // ผู้สร้าง
	UpdatedAt      time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`        // วันที่แก้ไข
	UpdatedBy      string         `gorm:"type:varchar(255)" json:"updatedBy"`     // ผู้แก้ไข
}

type Role struct {
	ID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"` // รหัสของบริษัท
	Name string    `gorm:"type:varchar(255)" json:"name"`  // ชื่อสิทธิ์
	// UserID         uuid.UUID       `gorm:"type:uuid;unique" json:"userID"`          // สิทธิผู้ใช้งาน
	Authorisations []Authorisation `gorm:"foreignKey:RoleID" json:"authorisations"` // สิทธิเมนู
	Status         bool            `gorm:"type:bool" json:"status"`                 // สถานะ
	CreatedAt      time.Time       `gorm:"autoCreateTime" json:"createdAt"`         // วันที่สร้าง
	CreatedBy      string          `gorm:"type:varchar(255)" json:"createdBy"`      // ผู้สร้าง
	UpdatedAt      time.Time       `gorm:"autoUpdateTime" json:"updatedAt"`         // วันที่แก้ไข
	UpdatedBy      string          `gorm:"type:varchar(255)" json:"updatedBy"`      // ผู้แก้ไข
}
type Authorisation struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`     // รหัสของ
	RoleID    uuid.UUID `gorm:"type:uuid" json:"roleID"`            // รหัสสิทธิ
	Menu      string    `gorm:"type:varchar(255)" json:"menu"`      // เมนู
	IsActive  bool      `gorm:"type:bool" json:"isActive"`          // ปิดเปิดการใช้งาน
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`    // วันที่สร้าง
	CreatedBy string    `gorm:"type:varchar(255)" json:"createdBy"` // ผู้สร้าง
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`    // วันที่แก้ไข
	UpdatedBy string    `gorm:"type:varchar(255)" json:"updatedBy"` // ผู้แก้ไข
}

type Notification struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`     // รหัสของข้อความ
	UserID       uuid.UUID `gorm:"type:uuid" json:"userID"`            // สิทธิผู้ใช้งาน สำหรับแจ้งเตือนแอฟ
	PlanMasterID uuid.UUID `gorm:"type:uuid" json:"planMasterID"`      // สำหรับแจ้งเตือนงาน
	Title        string    `gorm:"type:varchar(255)" json:"title"`     // หัวข้อ
	Message      string    `gorm:"type:text" json:"message"`           // ข้อความ
	Type         string    `gorm:"type:varchar(255)" json:"type"`      // ประเภท (แจ้งเตือนงาน, แจ้งเตือนแอฟ)
	IsRead       bool      `gorm:"type:bool" json:"isRead"`            // อ่าน/ไม่อ่าน
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createdAt"`    // วันที่สร้าง
	CreatedBy    string    `gorm:"type:varchar(255)" json:"createdBy"` // ผู้สร้าง
}

type MapUserJob struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`   // รหัส
	UserID    uuid.UUID `gorm:"type:uuid" json:"userID"`          // รหัสผู้ใช้งาน
	JobID     uuid.UUID `gorm:"type:uuid" json:"jobID"`           // รหัสงาน
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`  //
	Status    bool      `gorm:"type:bool" json:"status"`          // สถานะ
	Assigned  string    `gorm:"type:varchar(60)" json:"assigned"` // รหัสผู้ดูแลระบบ
	AgentKey  string    `gorm:"type:varchar(60)" json:"agentKey"` // รหัส Agent
}

type Templates struct {
	ID         uuid.UUID `json:"id"`         // ใช้ตัวพิมพ์ใหญ่สำหรับ JSON และ GORM
	PlanName   string    `json:"planName"`   // ชื่อแผน
	PlanDetail string    `json:"planDetail"` // รายละเอียดแผน
	Sequence   uint      `json:"sequence"`   // ลำดับ
}

// RolePermission represents the many-to-many relationship between roles and permissions
type RolePermission struct {
	RoleID       uuid.UUID   `gorm:"primaryKey;type:uuid" json:"roleId"`       // Foreign key to Role
	PermissionID uuid.UUID   `gorm:"primaryKey;type:uuid" json:"permissionId"` // Foreign key to Permission
	Role         *Role       `gorm:"foreignKey:RoleID" json:"-"`               // Relationship to Role
	Permission   *Permission `gorm:"foreignKey:PermissionID" json:"-"`         // Relationship to Permission
}

// Permission represents a system permission that can be assigned to roles
type Permission struct {
	ID          uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"type:varchar(100);uniqueIndex" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Active      bool      `gorm:"default:true" json:"active"`
	Roles       []*Role   `gorm:"many2many:role_permissions;" json:"roles,omitempty"`
}
