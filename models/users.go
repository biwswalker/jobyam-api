package models

import (
	"time"

	"github.com/google/uuid"
)

// Other structs and imports

type LoginUserResponse struct {
	ID             uuid.UUID               `json:"id"` // รหัสของผู้ใช้งาน
	Name           string                  `json:"name"`
	Phone          string                  `json:"phone"`
	BirthDay       time.Time               `json:"birthDay"`
	Email          string                  `json:"email"`
	Address        string                  `json:"address"`
	ContactName    string                  `json:"contactName"`
	ContactNumber  string                  `json:"contactNumber"`
	Relationship   string                  `json:"relationship"`
	Status         bool                    `json:"status"`
	AdvisorName    string                  `json:"advisorName"`
	AdvisorNumber  string                  `json:"advisorNumber"`
	AdvisorPayment string                  `json:"advisorPayment"`
	Notifications  []NotificationsResponse `json:"notifications"`
	Role           RoleSimple              `json:"role"`
}

type LoginUserAdminResponse struct {
	ID            uuid.UUID  `json:"id"` // รหัสของผู้ใช้งาน
	AgentKey      string     `json:"agentKey"`
	CompanyID     string     `json:"companyID"`
	ManpowerID    string     `json:"manpowerID"`
	Name          string     `json:"name"`
	Phone         string     `json:"phone"`
	BirthDay      time.Time  `json:"birthDay"`
	Email         string     `json:"email"`
	Address       string     `json:"address"`
	ContactName   string     `json:"contactName"`
	ContactNumber string     `json:"contactNumber"`
	Relationship  string     `json:"relationship"`
	Status        bool       `json:"status"`
	Role          RoleSimple `json:"role"`
}

type RoleSimple struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions,omitempty"`
}

// AdvisorUser represents a single advisor user in the system
type AdvisorUser struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Phone          string    `json:"phone"`
	BirthDay       time.Time `json:"birthDay"`
	ContactName    string    `json:"contactName"`
	ContactNumber  string    `json:"contactNumber"`
	Relationship   string    `json:"relationship"`
	AdvisorName    string    `json:"advisorName"`
	AdvisorNumber  string    `json:"advisorNumber"`
	AdvisorPayment *bool     `json:"advisorPayment"`
}

// AdvisorUserPagination contains pagination information for advisor users list
type AdvisorUserPagination struct {
	CurrentPage int `json:"currentPage"`
	TotalPages  int `json:"totalPages"`
	TotalItems  int `json:"totalItems"`
	PerPage     int `json:"perPage"`
}

// AdvisorUserListResponse is the response structure for listing advisor users
type AdvisorUserListResponse struct {
	Data       []AdvisorUser         `json:"data"`
	Pagination AdvisorUserPagination `json:"pagination"`
	Search     string                `json:"search,omitempty"`
}

type NotificationsResponse struct {
	CreatedAt time.Time `json:"createdAt"`
	Message   string    `json:"message"`
	Title     string    `json:"title"`
	Type      string    `json:"type"`
	IsRead    bool      `json:"isRead"`
}
