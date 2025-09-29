package controllers

import (
	"job-connect-api/entity/logs"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type StatusUpdateRequest struct {
	Status    *bool  `json:"status"`
	UpdatedBy string `json:"updatedBy"`
}

// UpdateJobTypeStatus updates the status of a JobType
func UpdateJobTypeStatusV2(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var req StatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status == nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	if err := services.UpdateJobTypeStatus(id, *req.Status, req.UpdatedBy); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Status updated successfully"})
}

// UpdateActivityJobStatus updates the status of an ActivityJob
func UpdateActivityJobStatusV2(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var req StatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status == nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	if err := services.UpdateActivityJobStatus(id, *req.Status, req.UpdatedBy); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Status updated successfully"})
}

// UpdateTemplateMasterStatus updates the status of a TemplateMaster
func UpdateTemplateMasterStatusV2(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var req StatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status == nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	if err := services.UpdateTemplateMasterStatus(id, *req.Status, req.UpdatedBy); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Status updated successfully"})
}

// UpdatePlanMasterStatus updates the status of a PlanMaster
func UpdatePlanMasterStatusV2(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var req StatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status == nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	if err := services.UpdatePlanMasterStatus(id, *req.Status, req.UpdatedBy); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Status updated successfully"})
}

// UpdateJobManpowerStatus updates the status of a JobManpower
func UpdateJobManpowerStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var req StatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status == nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	if err := services.UpdateJobManpowerStatus(id, *req.Status, req.UpdatedBy); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Status updated successfully"})
}

// UpdateUserStatus updates the status of a User
func UpdateUserStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var req StatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status == nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	if err := services.UpdateUserStatus(id, *req.Status, req.UpdatedBy); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Status updated successfully"})
}

// UpdateRoleStatus updates the status of a Role
func UpdateRoleStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var req StatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status == nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	if err := services.UpdateRoleStatus(id, *req.Status, req.UpdatedBy); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Status updated successfully"})
}

// UpdateMapUserJobStatus updates the status of a MapUserJob
func UpdateMapUserJobStatusV2(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var req StatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status == nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	if err := services.UpdateMapUserJobStatus(id, *req.Status, req.UpdatedBy); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Status updated successfully"})
}

func UpdateAdvisorPayment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	var req StatusUpdateRequest

	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   req.UpdatedBy,
			ActionType: utils.ActionUpdatePayment,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": utils.BuildLogJSONAny(map[string]interface{}{
					"id":        id,
					"status":    *req.Status,
					"updatedBy": req.UpdatedBy,
				}),
				"error":   err.Error(),
				"message": "Invalid ID format",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid ID format"})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   req.UpdatedBy,
			ActionType: utils.ActionUpdatePayment,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": utils.BuildLogJSONAny(map[string]interface{}{
					"id":        id,
					"status":    *req.Status,
					"updatedBy": req.UpdatedBy,
				}),
				"error":   err.Error(),
				"message": "Invalid ID format",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	if req.Status == nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   req.UpdatedBy,
			ActionType: utils.ActionUpdatePayment,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": utils.BuildLogJSONAny(map[string]interface{}{
					"id":        id,
					"status":    *req.Status,
					"updatedBy": req.UpdatedBy,
				}),
				"error":   "status is required",
				"message": "status is required",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	if err := services.UpdateAdvisorPayment(id, *req.Status); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   req.UpdatedBy,
			ActionType: utils.ActionUpdatePayment,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": utils.BuildLogJSONAny(map[string]interface{}{
					"id":        id,
					"status":    *req.Status,
					"updatedBy": req.UpdatedBy,
				}),
				"error":   err.Error(),
				"message": "Failed to update status",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   req.UpdatedBy,
		ActionType: utils.ActionUpdatePayment,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": utils.BuildLogJSONAny(map[string]interface{}{
				"id":        id,
				"status":    *req.Status,
				"updatedBy": req.UpdatedBy,
			}),
			"response": "Status updated successfully",
			"message":  "Status updated successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Status updated successfully"})
}
