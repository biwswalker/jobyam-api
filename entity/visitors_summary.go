package entity

import (
	"github.com/google/uuid"
	"time"
)

type VisitorsSummary struct {
	ID               uuid.UUID `json:"id"`
	Date             time.Time `json:"date"`
	ApplicationCount int       `json:"application_count"`
	WebsiteCount     int       `json:"website_count"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
