package models

import (
	"github.com/google/uuid"
)

type PlanMaster struct {
	ID               uuid.UUID `gorm:"type:uuid;primary_key"`
	JobID            uuid.UUID `gorm:"type:uuid"`
	MapUserJobId     uuid.UUID `gorm:"type:uuid"`
	TemplateMasterID uuid.UUID `gorm:"type:uuid"`
	PlanName         string    `json:"planName"`
	Sequence         int       `json:"sequence"`
	Detail           string
	DetailDate       string
	Status           bool
	// Active           bool
	SID             string `json:"sid"`
	SIDINT          int    `json:"sIdInt"`
	SubDetail       string
	AttractFile     string
	NameAttractFile string `json:"nameAttractFile"` // ชื่อไฟล์แนบ
	AttractFileDate string `json:"attractFileDate"`
	FileDownload    string `json:"fileDownload"` // fileDownload

	// CreatedAt   time.Time
	// UpdatedAt        time.Time
	Templates []Template `gorm:"-"` // Add this field for Templates
}

type PlanResponse struct {
	ID               uuid.UUID  `json:"id"`
	JobID            uuid.UUID  `json:"jobId"`
	MapUserJobId     uuid.UUID  `json:"mapUserJobId"`
	TemplateMasterID uuid.UUID  `json:"templateMasterId"`
	PlanName         string     `json:"planName"`
	Sequence         int        `json:"sequence"`
	Detail           string     `json:"detail"`
	DetailDate       string     `json:"detailDate"`
	Status           bool       `json:"status"`
	SubDetail        string     `json:"subDetail,omitempty"`
	AttractFile      string     `json:"attractFile,omitempty"`
	NameAttractFile  string     `json:"nameAttractFile,omitempty"` // ชื่อไฟล์แนบ
	AttractFileDate  string     `json:"attractFileDate"`
	FileDownload     string     `json:"fileDownload"` // fileDownload
	Templates        []Template `json:"templates"`    // Related sub-documents
}

type Template struct {
	ID              uuid.UUID `json:"id"`
	SID             int       `json:"sid"`
	Detail          string    `json:"detail"`
	SubDetail       string    `json:"subDetail"`
	AttractFile     string    `json:"attractFile"`
	NameAttractFile string    `json:"nameAttractFile"` // ชื่อไฟล์แนบ
	DetailDate      string    `json:"detailDate"`
	AttractFileDate string    `json:"attractFileDate"`
	Status          bool      `json:"status"`
	FileDownload    string    `json:"fileDownload"` // fileDownload
	// CreatedAt   time.Time
}
