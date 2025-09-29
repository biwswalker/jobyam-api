package controllers

import (
	"fmt"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type ReportController struct {
	service *services.ReportService
}

func NewReportController(service *services.ReportService) *ReportController {
	return &ReportController{service: service}
}

// GetSummaryReportInterestedUsers handles GET /reports/summary/interested-users
type SummaryReportRequest struct {
	JobManpowerID string `form:"jobManpowerId"`
	CompanyId     string `form:"companyId"`
	Page          int    `form:"page,default=1"`
	Limit         int    `form:"limit,default=10"`
	SortBy        string `form:"sortBy,default=created_at"`
	SortOrder     string `form:"sortOrder,default=desc"`
	Search        string `form:"search"`
	Format        string `form:"format"`
}

func isExportRequest(path string) bool {
	return strings.Contains(path, "/export/")
}

func createExcelFile(sheetName string, headers []string, data [][]interface{}) (*excelize.File, error) {
	f := excelize.NewFile()
	index, _ := f.NewSheet(sheetName)
	f.SetActiveSheet(index)

	// Set headers
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
	}

	// Set data
	for i, row := range data {
		for j, value := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2) // +2 because headers are in row 1
			f.SetCellValue(sheetName, cell, value)
		}
	}

	return f, nil
}

func GetInterestedUsers(ctx *gin.Context) {
	var req SummaryReportRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, []string{"Invalid query parameters"})
		return
	}

	// For Excel export, we want all records
	isExport := isExportRequest(ctx.Request.URL.Path) || req.Format == "excel"
	if isExport {
		req.Page = 1
		req.Limit = 10000 // Large enough to get all records
		req.Format = "excel"
	} else {
		// Set default format to json if not specified
		if req.Format == "" {
			req.Format = "json"
		}
		// Validate pagination for non-export requests
		if req.Page < 1 {
			req.Page = 1
		}
		if req.Limit < 1 || req.Limit > 100 {
			req.Limit = 10
		}
	}

	// Validate sort order
	if req.SortOrder != "asc" && req.SortOrder != "desc" {
		req.SortOrder = "desc"
	}

	// Validate sort by
	validSortFields := map[string]bool{
		"job":             true,
		"manpower_demand": true,
		"manpower_supply": true,
		"user":            true,
		"phone":           true,
		"created_at":      true,
	}

	if !validSortFields[req.SortBy] {
		req.SortBy = "created_at"
	}

	// Convert jobManpowerID to UUID
	jobManpowerID := ""
	if req.JobManpowerID != "" {
		jobManpowerID = req.JobManpowerID
	}

	companyId := ""
	if req.CompanyId != "" {
		companyId = req.CompanyId
	}

	report, pagination, err := services.GetInterestedUsersReport(
		jobManpowerID,
		companyId,
		req.Page,
		req.Limit,
		req.SortBy,
		req.SortOrder,
		req.Search,
	)

	if err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	if isExport {
		headers := []string{"Job", "Manpower Demand", "Manpower Supplier", "User", "Phone", "Created At"}
		var data [][]interface{}

		for _, item := range report {
			data = append(data, []interface{}{
				item.Job,
				item.ManpowerDemand,
				item.ManpowerSupply,
				item.User,
				item.Phone,
				item.CreatedAt,
			})
		}

		f, err := createExcelFile("Interested Users", headers, data)
		if err != nil {
			utils.JSONResponse(ctx, http.StatusInternalServerError, []string{"Error creating Excel file"})
			return
		}
		defer f.Close()

		// Set headers for file download
		ctx.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=interested_users_%s.xlsx", time.Now().Format("20060102150405")))

		// Write Excel file to response
		if err := f.Write(ctx.Writer); err != nil {
			utils.JSONResponse(ctx, http.StatusInternalServerError, []string{"Error writing Excel file"})
		}
		return
	}

	// Return JSON response for non-export requests
	utils.JSONResponse(ctx, http.StatusOK, gin.H{
		"data":       report,
		"pagination": pagination,
	})
}

func GetJobApplicants(ctx *gin.Context) {
	var req SummaryReportRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, []string{"Invalid query parameters"})
		return
	}

	// For Excel export, we want all records
	isExport := isExportRequest(ctx.Request.URL.Path) || req.Format == "excel"
	if isExport {
		req.Page = 1
		req.Limit = 10000 // Large enough to get all records
		req.Format = "excel"
	} else {
		// Set default format to json if not specified
		if req.Format == "" {
			req.Format = "json"
		}
		// Validate pagination for non-export requests
		if req.Page < 1 {
			req.Page = 1
		}
		if req.Limit < 1 || req.Limit > 100 {
			req.Limit = 10
		}
	}

	// Validate sort order
	if req.SortOrder != "asc" && req.SortOrder != "desc" {
		req.SortOrder = "desc"
	}

	// Validate sort by
	validSortFields := map[string]bool{
		"job":             true,
		"manpower_demand": true,
		"manpower_supply": true,
		"user":            true,
		"phone":           true,
		"plan_name":       true,
		"created_at":      true,
	}

	if !validSortFields[req.SortBy] {
		req.SortBy = "created_at"
	}

	// Convert jobManpowerID to UUID
	jobManpowerID := ""
	if req.JobManpowerID != "" {
		jobManpowerID = req.JobManpowerID
	}

	companyId := ""
	if req.CompanyId != "" {
		companyId = req.CompanyId
	}

	report, pagination, err := services.GetJobApplicantsReport(
		jobManpowerID,
		companyId,
		req.Page,
		req.Limit,
		req.SortBy,
		req.SortOrder,
		req.Search,
	)

	if err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	if isExport {
		headers := []string{"Job", "Manpower Demand", "Manpower Supplier", "User", "Phone", "Plan Name", "Created At"}
		var data [][]interface{}

		for _, item := range report {
			data = append(data, []interface{}{
				item.Job,
				item.ManpowerDemand,
				item.ManpowerSupply,
				item.User,
				item.Phone,
				item.PlanName,
				item.CreatedAt,
			})
		}

		f, err := createExcelFile("Job Applicants", headers, data)
		if err != nil {
			utils.JSONResponse(ctx, http.StatusInternalServerError, []string{"Error creating Excel file"})
			return
		}
		defer f.Close()

		// Set headers for file download
		ctx.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=job_applicants_%s.xlsx", time.Now().Format("20060102150405")))

		// Write Excel file to response
		if err := f.Write(ctx.Writer); err != nil {
			utils.JSONResponse(ctx, http.StatusInternalServerError, []string{"Error writing Excel file"})
		}
		return
	}

	// Return JSON response for non-export requests
	utils.JSONResponse(ctx, http.StatusOK, gin.H{
		"data":       report,
		"pagination": pagination,
	})
}

func GetReferralApplicants(ctx *gin.Context) {
	var req SummaryReportRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, []string{"Invalid query parameters"})
		return
	}

	// For Excel export, we want all records
	isExport := isExportRequest(ctx.Request.URL.Path) || req.Format == "excel"
	if isExport {
		req.Page = 1
		req.Limit = 10000 // Large enough to get all records
		req.Format = "excel"
	} else {
		// Set default format to json if not specified
		if req.Format == "" {
			req.Format = "json"
		}
		// Validate pagination for non-export requests
		if req.Page < 1 {
			req.Page = 1
		}
		if req.Limit < 1 || req.Limit > 100 {
			req.Limit = 10
		}
	}

	// Validate sort order
	if req.SortOrder != "asc" && req.SortOrder != "desc" {
		req.SortOrder = "desc"
	}

	// Validate sort by
	validSortFields := map[string]bool{
		"job":             true,
		"manpower_demand": true,
		"manpower_supply": true,
		"user":            true,
		"phone":           true,
		"plan_name":       true,
		"advisor_name":    true,
		"advisor_number":  true,
		"advisor_payment": true,
		"created_at":      true,
	}

	if !validSortFields[req.SortBy] {
		req.SortBy = "created_at"
	}

	// Convert jobManpowerID to UUID
	jobManpowerID := ""
	if req.JobManpowerID != "" {
		jobManpowerID = req.JobManpowerID
	}

	companyId := ""
	if req.CompanyId != "" {
		companyId = req.CompanyId
	}

	report, pagination, err := services.GetReferralApplicantsReport(
		jobManpowerID,
		companyId,
		req.Page,
		req.Limit,
		req.SortBy,
		req.SortOrder,
		req.Search,
	)

	if err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	if isExport {
		headers := []string{
			"Job",
			"Manpower Demand",
			"Manpower Supply",
			"User",
			"Phone",
			"Plan Name",
			"Advisor Name",
			"Advisor Number",
			"Advisor Payment",
			"Created At",
		}

		var data [][]interface{}
		for _, item := range report {
			data = append(data, []interface{}{
				item.Job,
				item.ManpowerDemand,
				item.ManpowerSupply,
				item.User,
				item.Phone,
				item.PlanName,
				item.AdvisorName,
				item.AdvisorNumber,
				item.AdvisorPayment,
				item.CreatedAt,
			})
		}

		f, err := createExcelFile("Referral Applicants", headers, data)
		if err != nil {
			utils.JSONResponse(ctx, http.StatusInternalServerError, []string{"Error creating Excel file"})
			return
		}
		defer f.Close()

		// Set headers for file download
		ctx.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=referral_applicants_%s.xlsx", time.Now().Format("20060102150405")))

		// Write Excel file to response
		if err := f.Write(ctx.Writer); err != nil {
			utils.JSONResponse(ctx, http.StatusInternalServerError, []string{"Error writing Excel file"})
		}
		return
	}

	// Return JSON response for non-export requests
	utils.JSONResponse(ctx, http.StatusOK, gin.H{
		"data":       report,
		"pagination": pagination,
	})
}
