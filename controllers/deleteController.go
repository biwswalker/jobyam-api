package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"

	"job-connect-api/entity/jobs"
	"job-connect-api/entity/logs"
	"job-connect-api/services"
	"job-connect-api/utils"
)

// DeleteJob handles the deletion of a job
func DeleteJob(c *gin.Context) {
	// Parse ID from URL
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   "Admin",
			ActionType: utils.ActionDeleteJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": c.Param("id"),
				"error":   err.Error(),
				"message": "Invalid Job ID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid ID format"})
		return
	}

	// Delete the job
	if err := services.DeleteJob(id); err != nil {
		if err == utils.ErrRecordNotFound {
			services.CreateLog(&logs.AdminLogs{
				Username:   "Admin",
				ActionType: utils.ActionDeleteJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": c.Param("id"),
					"error":   err.Error(),
					"message": "Job not found",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			utils.JSONResponse(c, http.StatusNotFound, []string{"Job not found"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete job"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   "Admin",
		ActionType: utils.ActionDeleteJob,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": c.Param("id"),
			"message": "Job deleted successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})
	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Job deleted successfully"})
}

// DeleteCompany handles the deletion of a company
func DeleteCompany(c *gin.Context) {
	// Parse ID from URL
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid ID format"})
		return
	}

	// Delete the company
	if err := services.DeleteCompany(id); err != nil {
		if err == utils.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Company not found"})
			return
		}
		if err == utils.ErrForeignKeyViolation {
			utils.JSONResponse(c, http.StatusConflict, []string{"Cannot delete company: it has associated jobs"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete company"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Company deleted successfully"})
}

// DeleteJobTypes handles the deletion of a job type
func DeleteJobTypes(c *gin.Context) {
	// Parse ID from URL
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid ID format"})
		return
	}

	// Start a transaction
	tx := utils.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Delete the job type
	if err := services.DeleteJobType(id); err != nil {
		tx.Rollback()
		if err == utils.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Job type not found"})
			return
		}
		if err == utils.ErrForeignKeyViolation {
			utils.JSONResponse(c, http.StatusConflict, []string{"Cannot delete job type: it has associated jobs"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete job type"})
		return
	}

	// Get all template masters
	var templateMasters []jobs.TemplateMaster
	if err := tx.Find(&templateMasters).Error; err != nil {
		tx.Rollback()
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to fetch template masters"})
		return
	}

	// Update job_type array in all template masters
	jobTypeIDStr := id.String()
	for _, tm := range templateMasters {
		// Create a new slice without the deleted job type ID
		var updatedJobTypes pq.StringArray
		for _, jt := range tm.JobType {
			if jt != jobTypeIDStr {
				updatedJobTypes = append(updatedJobTypes, jt)
			}
		}

		// Only update if the job type ID was actually removed
		if len(updatedJobTypes) < len(tm.JobType) {
			if err := tx.Model(&jobs.TemplateMaster{}).
				Where("id = ?", tm.ID).
				Update("job_type", updatedJobTypes).Error; err != nil {
				tx.Rollback()
				utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update template master"})
				return
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Transaction failed"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Job type deleted successfully"})
}

// DeleteJobManpower handles the deletion of a job manpower
func DeleteJobManpower(c *gin.Context) {
	// Parse ID from URL
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid ID format"})
		return
	}

	// Delete the job manpower and its associated S3 files
	if err := services.DeleteJobManpower(id); err != nil {
		if err == utils.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Job manpower not found"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete job manpower: " + err.Error()})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Job manpower deleted successfully"})
}
