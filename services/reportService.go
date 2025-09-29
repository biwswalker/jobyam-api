package services

import (
	"fmt"
	"job-connect-api/models"
	"job-connect-api/utils"
	"strings"

	"gorm.io/gorm"
)

type ReportService struct {
	db *gorm.DB
}

func NewReportService(db *gorm.DB) *ReportService {
	return &ReportService{db: db}
}

type Pagination struct {
	CurrentPage int   `json:"current_page"`
	TotalPages  int   `json:"total_pages"`
	TotalItems  int64 `json:"total_items"`
	Limit       int   `json:"limit"`
}

func GetInterestedUsersReport(
	jobManpowerID string,
	companyId string,
	page, limit int,
	sortBy, sortOrder, search string,
) ([]models.InterestedUserReport, *Pagination, error) {
	var results []models.InterestedUserReport
	var totalItems int64

	// Debug input parameters
	fmt.Printf("GetInterestedUsersReport - jobManpowerID: %s, companyId: %s, page: %d, limit: %d\n", jobManpowerID, companyId, page, limit)

	// Build the base query
	query := utils.DB.Table("map_user_jobs muj").
		Select(`
			j.title as job, 
			c."name" as manpower_demand, 
			jm."name" as manpower_supply, 
			u."name" as user, 
			u.phone, 
			muj.created_at`).
		Joins("INNER JOIN users u ON u.id = muj.user_id").
		Joins("INNER JOIN jobs j ON j.id = muj.job_id").
		Joins("INNER JOIN job_manpowers jm ON jm.id = j.job_manpower_id").
		Joins("INNER JOIN companies c ON c.id = j.company_id")

	// Apply filters
	if jobManpowerID != "" {
		query = query.Where("jm.id = ?", jobManpowerID)
	}
	fmt.Println("jobManpowerID", jobManpowerID)
	fmt.Println("companyId", companyId)
	if companyId != "" {
		query = query.Where("c.id = ?", companyId)
	}

	// Apply search
	if search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where(
			"j.title ILIKE ? OR c.name ILIKE ? OR jm.name ILIKE ? OR u.name ILIKE ? OR u.phone ILIKE ?",
			searchTerm, searchTerm, searchTerm, searchTerm, searchTerm,
		)
	}

	// Count total items for pagination
	if err := query.Count(&totalItems).Error; err != nil {
		return []models.InterestedUserReport{}, nil, fmt.Errorf("failed to count interested users: %v", err)
	}

	// Calculate pagination
	offset := (page - 1) * limit
	totalPages := int((totalItems + int64(limit) - 1) / int64(limit))

	// Apply sorting
	sortField := sortBy
	switch sortBy {
	case "manpower_demand":
		sortField = "c.name"
	case "manpower_supplier":
		sortField = "jm.name"
	case "user":
		sortField = "u.name"
	case "job":
		sortField = "j.title"
	case "phone":
		sortField = "u.phone"
	case "created_at":
		sortField = "muj.created_at"
	default:
		sortField = "muj.created_at"
	}

	// Debug: Print the query and parameters
	query = query.Debug()
	fmt.Println("JobManpowerID:", jobManpowerID)
	fmt.Println("CompanyID:", companyId)

	// Apply pagination and sorting
	err := query.
		Order(fmt.Sprintf("%s %s", sortField, strings.ToUpper(sortOrder))).
		Offset(offset).
		Limit(limit).
		Find(&results).Error

	if err != nil {
		return []models.InterestedUserReport{}, nil, fmt.Errorf("failed to fetch interested users: %v", err)
	}

	pagination := &Pagination{
		CurrentPage: page,
		TotalPages:  totalPages,
		TotalItems:  totalItems,
		Limit:       limit,
	}

	fmt.Println("results", results)
	return results, pagination, nil
}

func GetJobApplicantsReport(
	jobManpowerID string,
	companyId string,
	page, limit int,
	sortBy, sortOrder, search string,
) ([]models.JobApplicantReport, *Pagination, error) {
	var results []models.JobApplicantReport
	var totalItems int64

	// Build the base query
	query := utils.DB.Table("map_user_jobs muj").
		Select(`
			j.title as job, 
			c."name" as manpower_demand, 
			jm."name" as manpower_supply, 
			u."name" as user, 
			u.phone, 
			muj.created_at,
			pmm."name" as plan_name`).
		Joins("INNER JOIN users u ON u.id = muj.user_id").
		Joins("INNER JOIN jobs j ON j.id = muj.job_id").
		Joins("INNER JOIN job_manpowers jm ON jm.id = j.job_manpower_id").
		Joins("INNER JOIN companies c ON c.id = j.company_id").
		Joins(`INNER JOIN plan_master_models pmm ON pmm.id = (
			SELECT p1.id
			FROM plan_master_models p1
			WHERE 
				p1.map_user_job_id = muj.id
				AND p1.status = true
				AND p1.active = false
			ORDER BY p1.sequence DESC
			LIMIT 1
		)`).
		Where("muj.status = true")

	// Apply filters
	if jobManpowerID != "" {
		query = query.Where("jm.id = ?", jobManpowerID)
	}

	if companyId != "" {
		query = query.Where("c.id = ?", companyId)
	}

	// Apply search
	if search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where(
			"j.title ILIKE ? OR c.name ILIKE ? OR jm.name ILIKE ? OR u.name ILIKE ? OR u.phone ILIKE ? OR pmm.name ILIKE ?",
			searchTerm, searchTerm, searchTerm, searchTerm, searchTerm, searchTerm,
		)
	}

	// Count total items for pagination
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to count job applicants: %v", err)
	}

	// Calculate pagination
	offset := (page - 1) * limit
	totalPages := int((totalItems + int64(limit) - 1) / int64(limit))

	// Apply sorting
	sortField := sortBy
	switch sortBy {
	case "manpower_demand":
		sortField = "c.name"
	case "manpower_supplier":
		sortField = "jm.name"
	case "user":
		sortField = "u.name"
	case "job":
		sortField = "j.title"
	case "phone":
		sortField = "u.phone"
	case "plan_name":
		sortField = "pmm.name"
	case "created_at":
		sortField = "muj.created_at"
	default:
		sortField = "muj.created_at DESC"
	}

	// Apply pagination and sorting
	err := query.
		Order(fmt.Sprintf("%s %s", sortField, strings.ToUpper(sortOrder))).
		Offset(offset).
		Limit(limit).
		Find(&results).Error

	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch job applicants: %v", err)
	}

	pagination := &Pagination{
		CurrentPage: page,
		TotalPages:  totalPages,
		TotalItems:  totalItems,
		Limit:       limit,
	}

	return results, pagination, nil
}

func GetReferralApplicantsReport(
	jobManpowerID string,
	companyId string,
	page, limit int,
	sortBy, sortOrder, search string,
) ([]models.ReferralApplicantsReport, *Pagination, error) {
	var results []models.ReferralApplicantsReport
	var totalItems int64

	// Build the base query with the new JOIN and WHERE conditions
	query := utils.DB.Table("map_user_jobs muj").
		Select(`
			j.title as job, 
			c."name" as manpower_demand, 
			jm."name" as manpower_supply, 
			u."name" as user, 
			u.phone, 
			muj.created_at,
			pmm."name" as plan_name,
			u.advisor_name,
			u.advisor_number,
			u.advisor_payment`).
		Joins("INNER JOIN users u ON u.id = muj.user_id").
		Joins("INNER JOIN jobs j ON j.id = muj.job_id").
		Joins("INNER JOIN job_manpowers jm ON jm.id = j.job_manpower_id").
		Joins("INNER JOIN companies c ON c.id = j.company_id").
		Joins(`INNER JOIN plan_master_models pmm ON pmm.id = (
			SELECT p1.id
			FROM plan_master_models p1
			WHERE 
				p1.map_user_job_id = muj.id
				AND p1.status = true
				AND p1.active = false
			ORDER BY p1.sequence DESC
			LIMIT 1
		)`).
		Where("muj.status = true AND u.advisor_number != '' AND u.advisor_name != ''")

	// Apply filters
	if jobManpowerID != "" {
		query = query.Where("jm.id = ?", jobManpowerID)
	}

	if companyId != "" {
		query = query.Where("c.id = ?", companyId)
	}

	// Apply search with additional fields
	if search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where(
			"j.title ILIKE ? OR c.name ILIKE ? OR jm.name ILIKE ? OR u.name ILIKE ? OR u.phone ILIKE ? OR pmm.name ILIKE ? OR u.advisor_name ILIKE ? OR u.advisor_number ILIKE ?",
			searchTerm, searchTerm, searchTerm, searchTerm, searchTerm, searchTerm, searchTerm, searchTerm,
		)
	}

	// Count total items for pagination
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to count referral applicants: %v", err)
	}

	// Calculate pagination
	offset := (page - 1) * limit
	totalPages := int((totalItems + int64(limit) - 1) / int64(limit))

	// Apply sorting with additional sortable fields
	sortField := sortBy
	switch sortBy {
	case "manpower_demand":
		sortField = "c.name"
	case "manpower_supplier":
		sortField = "jm.name"
	case "user":
		sortField = "u.name"
	case "job":
		sortField = "j.title"
	case "phone":
		sortField = "u.phone"
	case "plan_name":
		sortField = "pmm.name"
	case "advisor_name":
		sortField = "u.advisor_name"
	case "advisor_number":
		sortField = "u.advisor_number"
	case "created_at":
		sortField = "muj.created_at"
	default:
		sortField = "muj.created_at DESC"
	}

	// Apply pagination and sorting
	err := query.
		Order(fmt.Sprintf("%s %s", sortField, strings.ToUpper(sortOrder))).
		Offset(offset).
		Limit(limit).
		Find(&results).Error

	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch referral applicants: %v", err)
	}

	pagination := &Pagination{
		CurrentPage: page,
		TotalPages:  totalPages,
		TotalItems:  totalItems,
		Limit:       limit,
	}

	return results, pagination, nil
}
