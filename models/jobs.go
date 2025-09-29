package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type JobResponse struct {
	ID                  uuid.UUID          `json:"id"`
	Title               string             `json:"title"`
	TitleMedia          string             `json:"titleMedia"`
	JobOwner            string             `json:"jobOwner"`
	Score               string             `json:"score"`
	JobSalary           string             `json:"jobSalary"`
	JobDate             string             `json:"jobDate"`
	JobTime             string             `json:"jobTime"`
	Description         string             `json:"description"`
	Qualifications      string             `json:"qualifications"`
	Address             string             `json:"address"`
	Location            string             `json:"location"`
	CandidateCriteria   string             `json:"candidateCriteria"`
	CompanyName         string             `json:"companyName"`
	JobTypeName         string             `json:"jobTypeName"`
	IsLike              bool               `json:"isLike"`
	Status              bool               `json:"status"`
	AcceptingPosition   uint               `gorm:"type:int" json:"acceptingPosition"` // AcceptingPosition
	JobTypeId           uuid.UUID          `json:"jobTypeId"`
	CompanyId           uuid.UUID          `json:"companyId"`
	JobManpowerId       uuid.UUID          `json:"jobManpowerId"`
	JobManpowerName     string             `json:"jobManpowerName"`
	Images              []string           `json:"images" gorm:"-"`
	Videos              []string           `json:"videos" gorm:"-"`
	JobManpowerDetail   *JobManpowerDetail `json:"jobManpowerDetail,omitempty" gorm:"-"`
	WorkingHoursPerWeek Float2Decimal      `gorm:"type:decimal(5,2)" json:"workingHoursPerWeek"`
}

type JobResponseByID struct {
	ID                  uuid.UUID           `json:"id"`
	Title               string              `json:"title"`
	TitleMedia          string              `json:"titleMedia"`
	JobOwner            string              `json:"jobOwner"`
	Score               string              `json:"score"`
	JobSalary           string              `json:"jobSalary"`
	SalaryStart         string              `json:"salaryStart"`
	SalaryEnd           string              `json:"salaryEnd"`
	JobDate             string              `json:"jobDate"`
	JobTime             string              `json:"jobTime"`
	Description         string              `json:"description"`
	Qualifications      string              `json:"qualifications"`
	Address             string              `json:"address"`
	Location            string              `json:"location"`
	CandidateCriteria   string              `json:"candidateCriteria"`
	CompanyName         string              `json:"companyName"`
	JobTypeName         string              `json:"jobTypeName"`
	IsLike              bool                `json:"isLike"`
	Status              bool                `json:"status"`
	AcceptingPosition   uint                `gorm:"type:int" json:"acceptingPosition"` // AcceptingPosition
	JobTypeId           uuid.UUID           `json:"jobTypeId"`
	CompanyId           uuid.UUID           `json:"companyId"`
	JobManpowerId       uuid.UUID           `json:"jobManpowerId"`
	Images              []string            `json:"images"`
	Videos              []string            `json:"videos"`
	ImagesWithID        []map[string]string `json:"imagesWithId"` // Contains both ID and URL
	VideosWithID        []map[string]string `json:"videosWithId"` // Contains both ID and URL
	JobManpowerDetail   *JobManpowerDetail  `json:"jobManpowerDetail,omitempty" gorm:"-"`
	WorkingHoursPerWeek Float2Decimal       `gorm:"type:decimal(5,2)" json:"workingHoursPerWeek"`
}

type JobType struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	SubName string    `gorm:"type:varchar(255)" json:"subName"` // ชื่อประเภทงาน
	Status  bool      `gorm:"type:bool" json:"status"`          // สถานะ
}

type JobManpowerDetail struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Detail         string    `json:"detail"`
	Contract       string    `json:"contract"`
	ContractNumber string    `json:"contractNumber"`
	Certificate    string    `json:"certificate"`
	Address        string    `json:"address"`
	Location       string    `json:"location"`
	Status         bool      `gorm:"type:bool" json:"status"`
}

type TemplateMaster struct {
	ID       uuid.UUID `json:"id"`
	PlanName string    `json:"planName"`
}

type MatchUserResponse struct {
	ID            uuid.UUID `json:"id"`            // u.id
	MapUserJobID  uuid.UUID `json:"mapUserJobId"`  // muj.id
	Sequence      int       `json:"sequence"`      // pmm.sequence
	PlanName      string    `json:"planName"`      // pmm.name
	PlanDate      time.Time `json:"planDate"`      // pmm.updated_at
	Phone         string    `json:"phone"`         // u.phone
	Name          string    `json:"name"`          // u.name
	Company       string    `json:"company"`       // c.name
	Manpower      string    `json:"manpower"`      // jm.name
	ContactName   string    `json:"contactName"`   // u.contact_name
	ContactNumber string    `json:"contactNumber"` // u.contact_number
	BirthDay      time.Time `json:"birthDay"`      // u.birth_day
	Age           int       `json:"age"`           // extract(year from AGE(u.birth_day)) as age
	Assigned      string    `json:"assigned"`      // muj.assigned
	Status        bool      `json:"status"`        // muj.status
}

type MatchUserActivityResponse struct {
	Company       string    `json:"company"`
	Manpower      string    `json:"manpower"`
	ID            uuid.UUID `json:"id"`            // u.id
	Phone         string    `json:"phone"`         // u.phone
	Name          string    `json:"name"`          // u.name
	ContactName   string    `json:"contactName"`   // u.contact_name
	ContactNumber string    `json:"contactNumber"` // u.contact_number
	BirthDay      time.Time `json:"birthDay"`      // u.birth_day
	Age           int       `json:"age"`           // extract(year from AGE(u.birth_day)) as age
	Status        bool      `json:"status"`        // muj.status
	JobID         uuid.UUID `json:"jobId"`         // j.id
	Title         string    `json:"title"`         // j.title
	TitleMedia    string    `json:"titleMedia"`    // j.title_media
	JobSalary     string    `json:"jobSalary"`     // CONCAT(j.salary_start, ' - ', j.salary_end)
	JobDate       string    `json:"jobDate"`       // CONCAT(j.start_date, ' - ', j.end_date)
	JobTime       string    `json:"jobTime"`       // CONCAT(j.time_start, ' - ', j.time_end)
}

type MatchUserJobResponse struct {
	MapUserJobID uuid.UUID `json:"mapUserJobId"` // muj.id
	JobID        uuid.UUID `json:"jobId"`        // j.id
	Job          string    `json:"job"`          // j.title
	TitleMedia   string    `json:"titleMedia"`   // j.title_media
	Company      string    `json:"company"`      // c.name
	JobTypeName  string    `json:"jobTypeName"`  // jt.name
	SubName      string    `json:"subName"`      // jt.sub_name
	CreatedAt    time.Time `json:"createdAt"`    // muj.created_at
	Status       bool      `json:"status"`       // muj.status
	JobScore     float64   `json:"jobScore"`     // j.score
	JobSalary    string    `json:"jobSalary"`    // CONCAT(j.salary_start, ' - ', j.salary_end)
	JobDate      string    `json:"jobDate"`      // CONCAT(j.start_date, ' - ', j.end_date)
	JobTime      string    `json:"jobTime"`      // CONCAT(j.time_start, ' - ', j.time_end)
}

type JobManpower struct {
	ID             uuid.UUID `json:"id"`             // jmd.id
	Name           string    `json:"name"`           // jmd.name
	Detail         string    `json:"detail"`         // jmd.detail
	Contract       string    `json:"contract"`       // jmd.contract
	ContractNumber string    `json:"contractNumber"` // jmd.contract_number
	Certificate    string    `json:"certificate"`    // jmd.certificate
	Address        string    `json:"address"`        // jmd.address
	Location       string    `json:"location"`       // jmd.location
}

type JobDocument struct {
	ID   int    `gorm:"type:uuid;primaryKey" json:"id"` // id
	Seq  int    `gorm:"type:varchar(255)" json:"seq"`   // seq
	Name string `gorm:"type:varchar(255)" json:"name"`  // name
}

type Float2Decimal float64

func (f Float2Decimal) MarshalJSON() ([]byte, error) {
	// format เป็นทศนิยม 2 ตำแหน่งโดยไม่ใส่เครื่องหมายคำพูด
	s := fmt.Sprintf("%.2f", f)
	return []byte(s), nil
}

func (f *Float2Decimal) UnmarshalJSON(data []byte) error {
	data = bytes.Trim(data, `"`) // เผื่อ input มาจาก string
	var v float64
	if err := json.Unmarshal(data, &v); err != nil {
		// fallback: ลอง parse จาก string
		_, err := fmt.Sscanf(string(data), "%f", &v)
		if err != nil {
			return err
		}
	}
	*f = Float2Decimal(v)
	return nil
}
