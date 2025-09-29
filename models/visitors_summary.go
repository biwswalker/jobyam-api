package models

import (
	"github.com/google/uuid"
	"time"
)

type VisitorsSummary struct {
	ID               uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Date             time.Time `gorm:"type:date;not null" json:"date"`
	ApplicationCount int       `gorm:"column:application_count;default:0;not null" json:"application_count"`
	WebsiteCount     int       `gorm:"column:website_count;default:0;not null" json:"website_count"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName overrides the table name used by GORM for VisitorsSummary
func (VisitorsSummary) TableName() string {
	return "visitors_summary"
}
