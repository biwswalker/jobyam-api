package controllers

import (
	"net/http"
	"strconv"

	"job-connect-api/entity/jobs"
	"job-connect-api/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetTemplateMasterPlans(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	searchTerm := c.Query("search")

	// Ensure page and pageSize are valid
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	// Build base query
	db := utils.DB.Model(&jobs.TemplateMaster{})

	// Apply search filter if search term is provided
	if searchTerm != "" {
		searchPattern := "%" + searchTerm + "%"
		db = db.Where("plan_name ILIKE ? OR plan_detail ILIKE ?", searchPattern, searchPattern)
	}

	// Query to get total count
	var total int64
	if err := db.Count(&total).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to count templates"})
		return
	}

	// Define a struct to hold job type info
	type JobTypeInfo struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		SubName string `json:"subName"`
	}

	// Query to get paginated template masters with job type details
	var results []struct {
		jobs.TemplateMaster
		JobTypes []JobTypeInfo `json:"jobTypes" gorm:"-"`
	}

	// First, get all template masters with pagination
	var templates []jobs.TemplateMaster
	tx := db.Order("sequence ASC").
		Offset(offset).
		Limit(pageSize).
		Find(&templates)

	if tx.Error != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to retrieve templates: " + tx.Error.Error()})
		return
	}

	// For each template, get its job types
	for i, tmpl := range templates {
		var jobTypes []JobTypeInfo
		if len(tmpl.JobType) > 0 {
			err := utils.DB.Raw(`
				SELECT id::text as id, name, sub_name 
				FROM job_types 
				WHERE id::text = ANY(?)`, tmpl.JobType).
				Scan(&jobTypes).Error

			if err != nil {
				utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to retrieve job types: " + err.Error()})
				return
			}
		}

		results = append(results, struct {
			jobs.TemplateMaster
			JobTypes []JobTypeInfo `json:"jobTypes" gorm:"-"`
		}{
			TemplateMaster: tmpl,
			JobTypes:       jobTypes,
		})

		// Update the job type in the original template for the response
		templates[i].JobType = nil // Clear the original job type IDs since we're using JobTypes now
	}

	if tx.Error != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to retrieve templates: " + tx.Error.Error()})
		return
	}

	// Convert results to the expected format
	var response = make([]map[string]interface{}, len(results))
	for i, result := range results {
		// If no job types, set to empty array instead of null
		jobTypes := result.JobTypes
		if jobTypes == nil {
			jobTypes = []JobTypeInfo{}
		}

		response[i] = map[string]interface{}{
			"id":         result.ID,
			"planName":   result.PlanName,
			"planDetail": result.PlanDetail,
			"jobType":    jobTypes,
			"sequence":   result.Sequence,
			"status":     result.Status,
			"createdAt":  result.CreatedAt,
			"createdBy":  result.CreatedBy,
			"updatedAt":  result.UpdatedAt,
			"updatedBy":  result.UpdatedBy,
		}
	}

	// Return paginated response
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"data": response,
		"pagination": gin.H{
			"currentPage": page,
			"pageSize":    pageSize,
			"totalItems":  total,
			"totalPages":  int((total + int64(pageSize) - 1) / int64(pageSize)),
		},
	})
}

func GetTemplateMasterPlansByID(c *gin.Context) {
	templateID := c.Param("id")

	// Define a struct to hold job type info
	type JobTypeInfo struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		SubName string `json:"subName"`
	}

	// Get the template
	var template jobs.TemplateMaster
	if err := utils.DB.First(&template, "id = ?", templateID).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "Template not found"})
		return
	}

	// Get job types for this template
	var jobTypes []JobTypeInfo
	if len(template.JobType) > 0 {
		err := utils.DB.Raw(`
			SELECT id::text as id, name, sub_name 
			FROM job_types 
			WHERE id::text = ANY(?)`, template.JobType).
			Scan(&jobTypes).Error

		if err != nil {
			utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to retrieve job types: " + err.Error()})
			return
		}
	}

	// Prepare response in the same format as GetTemplateMasterPlans
	response := map[string]interface{}{
		"id":         template.ID,
		"planName":   template.PlanName,
		"planDetail": template.PlanDetail,
		"jobType":    jobTypes,
		"sequence":   template.Sequence,
		"status":     template.Status,
		// "createdAt":  template.CreatedAt,
		// "createdBy":  template.CreatedBy,
		// "updatedAt":  template.UpdatedAt,
		// "updatedBy":  template.UpdatedBy,
	}

	// Return the response with the same structure as GetTemplateMasterPlans
	utils.JSONResponse(c, http.StatusOK, response)
}

func SelectTemplateMaster(c *gin.Context) {
	var templates []struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}

	if err := utils.DB.Model(&jobs.TemplateMaster{}).
		Select("id, plan_name as name").
		Order("sequence ASC").
		Find(&templates).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to fetch template masters"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, templates)
}

// CreateTemplateMaster handles the creation of a new TemplateMaster
func CreateTemplateMaster(c *gin.Context) {
	var template jobs.TemplateMaster

	// Bind JSON payload to the model
	if err := c.ShouldBindJSON(&template); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// Generate a new UUID for the template
	template.ID = uuid.New()

	// Save the template to the database
	if err := utils.DB.Create(&template).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create template"})
		return
	}

	utils.JSONResponse(c, http.StatusCreated, template)
}

func UpdateTemplateMaster(c *gin.Context) {
	templateID := c.Param("id")
	var template jobs.TemplateMaster

	// Bind JSON payload to the model
	if err := c.ShouldBindJSON(&template); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// Check if the template exists
	if err := utils.DB.First(&jobs.TemplateMaster{}, "id = ?", templateID).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, []string{"Template not found"})
		return
	}

	// Update the template
	if err := utils.DB.Model(&jobs.TemplateMaster{}).Where("id = ?", templateID).Updates(template).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update template"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Template updated successfully"})
}

func RemoveTemplateMaster(c *gin.Context) {
	// Try to get ID from query parameter first
	templateID := c.Param("id")

	// If not in query param, try to get from JSON body
	if templateID == "" {
		var template jobs.TemplateMaster
		if err := c.ShouldBindJSON(&template); err == nil {
			templateID = template.ID.String()
		}
	}

	// Validate ID
	if templateID == "" {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Template ID is required"})
		return
	}

	// Convert string ID to UUID
	id, err := uuid.Parse(templateID)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid template ID format"})
		return
	}

	// Check if the template exists
	template := jobs.TemplateMaster{ID: id}
	if err := utils.DB.First(&template).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "Template not found"})
		return
	}

	// Delete the template
	if err := utils.DB.Delete(&template).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to delete template"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Template deleted successfully"})
}

// filepath: e:\Projects\JobConnect\job-connect-api\controllers\masterController.go
func GetTemplatesByJobType(c *gin.Context) {
	jobType := c.Param("jobType") // Get the JobType from the URL parameter

	var templates []struct {
		PlanName   string `json:"planName"`
		PlanDetail string `json:"planDetail"`
		Sequence   uint   `json:"sequence"`
	}

	// Query the database for templates that include the specified JobType
	if err := utils.DB.Model(&jobs.TemplateMaster{}).
		Select("plan_name, plan_detail, sequence").
		Where("? = ANY(job_type)", jobType).
		Order("sequence ASC").
		Scan(&templates).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve templates"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, templates)
}
