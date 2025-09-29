package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"job-connect-api/entity/jobs"
	"job-connect-api/entity/logs"
	"job-connect-api/entity/users"
	"job-connect-api/services"
	"job-connect-api/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GetMapUserJobByRole handles GET /mapuserjob with role-based filtering
func GetMapUserJobByRole(c *gin.Context) {
	role := c.Query("role")
	userID := c.Query("user_id")
	checkStatus := c.Query("checkStatus")

	// New params for search, sort, paging
	search := c.DefaultQuery("search", "")
	sortOrder := c.DefaultQuery("sortOrder", "asc")
	sortField := c.DefaultQuery("sortField", "name") // Default sort by name
	page := 1
	if p := c.DefaultQuery("page", "1"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	limit := 10
	if l := c.DefaultQuery("limit", "10"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}

	results, total, err := services.GetMapUserJobByRole(role, userID, checkStatus == "true", search, sortField, sortOrder, page, limit)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID,
			ActionType: utils.ActionGetMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": map[string]interface{}{
					"role":        role,
					"user_id":     userID,
					"checkStatus": checkStatus,
					"search":      search,
					"sortOrder":   sortOrder,
					"page":        page,
					"limit":       limit,
				},
				"error":   err.Error(),
				"message": "Failed to retrieve map user job",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userID,
		ActionType: utils.ActionGetMapUserJob,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": map[string]interface{}{
				"role":        role,
				"user_id":     userID,
				"checkStatus": checkStatus,
				"search":      search,
				"sortOrder":   sortOrder,
				"page":        page,
				"limit":       limit,
			},
			"response": results,
			"message":  "Success to retrieve map user job",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"total": total,
		"page":  page,
		"limit": limit,
		"data":  results,
	})
}

func GetActivity(c *gin.Context) {
	role := c.Query("role")
	userID := c.Query("user_id")
	flag := c.Query("flag")

	actionType := ""
	if flag == "success" {
		actionType = utils.ActionSuccessJob
	} else if flag == "delayed" {
		actionType = utils.ActionDelayedJob
	} else {
		actionType = utils.ActionTotalJob
	}

	results, err := services.GetActivityService(role, userID, flag)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID,
			ActionType: actionType,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": role + " " + userID + " " + flag,
				"error":   err.Error(),
				"message": "Failed to retrieve map user job",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userID,
		ActionType: actionType,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  role + " " + userID + " " + flag,
			"response": results,
			"message":  "Success to retrieve map user job",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})
	utils.JSONResponse(c, http.StatusOK, results)
}

// InsertMapUserJob creates a new mapping between a user and a job
func InsertMapUserJob(c *gin.Context) {
	var mapping users.MapUserJob

	// Bind the JSON payload
	if err := c.ShouldBindJSON(&mapping); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   mapping.UserID.String(),
			ActionType: utils.ActionInsertMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": mapping,
				"error":   err.Error(),
				"message": "Invalid request payload",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// ถ้ามี AgentKey ให้ใช้ AgentKey ไปค้นหา user ที่ AgentKey ตรงกัน แล้วนำ id มาเป็น UserID, ใส่ AgentKey ใน mapping, และตั้ง Status เป็น true ทันที
	if mapping.AgentKey != "" {
		var agentUser users.User
		err := utils.DB.Where("agent_key = ?", mapping.AgentKey).First(&agentUser).Error
		if err == nil {
			mapping.Assigned = agentUser.ID.String()
			mapping.Status = true
		}
	}

	count, err := services.ValidateMapUserJob(&mapping)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   mapping.UserID.String(),
			ActionType: utils.ActionInsertMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": mapping,
				"error":   err.Error(),
				"message": "Mapping limit exceeded",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusOK, gin.H{"message": err.Error()})
		return
	}

	if count >= 5 {
		services.CreateLog(&logs.AdminLogs{
			Username:   mapping.UserID.String(),
			ActionType: utils.ActionInsertMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": mapping,
				"message": "Mapping limit exceeded",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusOK, gin.H{"message": gin.H{"TH": "ขออภัยผู้ใช้งานได้กดสนใจงานครบ 5 รายการแล้ว", "EN": "You have already selected 5 jobs of interest."}})
		return
	}

	duplicateCount, err := services.ValidateMapUserJobDuplicate(&mapping)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   mapping.UserID.String(),
			ActionType: utils.ActionInsertMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": mapping,
				"error":   err.Error(),
				"message": "Failed to insert map user job",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	if duplicateCount > 0 {
		utils.JSONResponse(c, http.StatusOK, gin.H{"message": gin.H{"TH": "ขออภัยผู้ใช้งานได้กดสนใจงานนี้แล้ว", "EN": "You have already selected this job."}})
		return
	}

	result, err := services.InsertMapUserJob(&mapping)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   mapping.UserID.String(),
			ActionType: utils.ActionInsertMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": mapping,
				"error":   err.Error(),
				"message": "Failed to insert map user job",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	// ดึงข้อมูล user เพิ่มเติมเพื่อใช้ในการแจ้งเตือน
	var user users.User
	if err := utils.DB.First(&user, "id = ?", mapping.UserID).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   mapping.UserID.String(),
			ActionType: utils.ActionInsertMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"reque	st": mapping,
				"error":    err.Error(),
				"message":  "Failed to retrieve user info for notification",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		fmt.Printf("Failed to retrieve user info for notification: %v\n", err)
	}

	// ดึงข้อมูล job เพิ่มเติมเพื่อใช้ในการแจ้งเตือน
	var job jobs.Job
	if err := utils.DB.First(&job, "id = ?", mapping.JobID).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   mapping.UserID.String(),
			ActionType: utils.ActionInsertMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": mapping,
				"error":   err.Error(),
				"message": "Job not found",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	// สร้างข้อความสำหรับการแจ้งเตือน
	userName := user.Name
	if userName == " " { // ถ้าไม่มีชื่อ-นามสกุล
		userName = user.Name // ใช้ username แทน
	}

	jobName := job.Title
	if jobName == "" { // ถ้าไม่มีชื่องาน
		jobName = "งานใหม่" // ใช้ "งานใหม่" แทน
	}

	title := "มีสนใจสมัครงาน"
	detail := fmt.Sprintf("ผู้ใช้ %s สนใจงาน %s", userName, jobName)

	// สร้าง notification service

	assigned, _ := uuid.Parse(mapping.Assigned)

	// ส่งการแจ้งเตือนไปยัง admin ทั้งหมด
	if err := CreateNotificationAdmin(c,
		assigned,
		detail,
		"job",
		"system",
		title,
	); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   mapping.UserID.String(),
			ActionType: utils.ActionInsertMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": mapping,
				"error":   err.Error(),
				"message": "Failed to create notification",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create notification"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   mapping.UserID.String(),
		ActionType: utils.ActionInsertMapUserJob,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  mapping,
			"response": result,
			"message":  "Notification sent successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})

	utils.JSONResponse(c, http.StatusCreated, result)
}

func DeleteMapUserJob(c *gin.Context) {
	userIDParam := c.Query("userId")
	jobIDParam := c.Query("jobId")

	// Parse user and job IDs
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userIDParam,
			ActionType: utils.ActionDeleteMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userIDParam + " " + jobIDParam,
				"error":   err.Error(),
				"message": "Invalid userID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid userID"})
		return
	}

	jobID, err := uuid.Parse(jobIDParam)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userIDParam,
			ActionType: utils.ActionDeleteMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userIDParam + " " + jobIDParam,
				"error":   err.Error(),
				"message": "Invalid jobID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid jobID"})
		return
	}

	// ตรวจสอบว่ามีข้อมูลและเช็ค Status
	var mapUserJob users.MapUserJob
	if err := utils.DB.Where("user_id = ? AND job_id = ?", userID, jobID).First(&mapUserJob).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			services.CreateLog(&logs.AdminLogs{
				Username:   userIDParam,
				ActionType: utils.ActionDeleteMapUserJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": userIDParam + " " + jobIDParam,
					"error":   err.Error(),
					"message": "Mapping not found",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			utils.JSONResponse(c, http.StatusNotFound, []string{"Mapping not found"})
		} else {
			services.CreateLog(&logs.AdminLogs{
				Username:   userIDParam,
				ActionType: utils.ActionDeleteMapUserJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": userIDParam + " " + jobIDParam,
					"error":   err.Error(),
					"message": "Failed to retrieve mapping",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve mapping"})
		}
		return
	}

	// ตรวจสอบ Status ว่าเป็น true หรือไม่
	if mapUserJob.Status {
		services.CreateLog(&logs.AdminLogs{
			Username:   userIDParam,
			ActionType: utils.ActionDeleteMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userIDParam + " " + jobIDParam,
				"error":   "Cannot delete mapping with inactive status",
				"message": "Cannot delete mapping with inactive status",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusForbidden, []string{"Cannot delete mapping with inactive status"})
		return
	}

	// Delete the mapping record
	if err := utils.DB.Where("user_id = ? AND job_id = ?", userID, jobID).Delete(&users.MapUserJob{}).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userIDParam,
			ActionType: utils.ActionDeleteMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userIDParam + " " + jobIDParam,
				"error":   err.Error(),
				"message": "Failed to delete mapping",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete mapping"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userIDParam,
		ActionType: utils.ActionDeleteMapUserJob,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  userIDParam + " " + jobIDParam,
			"response": "Mapping deleted successfully",
			"message":  "Mapping deleted successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})

	utils.JSONResponse(c, http.StatusOK, []string{"Mapping deleted successfully"})
}

func UpdateAssigned(c *gin.Context) {
	var input struct {
		ID       uuid.UUID `json:"id" binding:"required"`
		Assigned string    `json:"assigned" binding:"required"`
		AgentKey string    `json:"agentKey"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	var mapUserJob users.MapUserJob
	if err := utils.DB.First(&mapUserJob, "id = ?", input.ID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"MapUserJob not found"})
		} else {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve MapUserJob"})
		}
		return
	}

	mapUserJob.Assigned = input.Assigned
	mapUserJob.AgentKey = input.AgentKey
	// fmt.Println("mapUserJob.Assigned", mapUserJob.Assigned)
	// fmt.Println("mapUserJob.AgentKey", mapUserJob.AgentKey)
	if err := utils.DB.Model(&mapUserJob).Select("Assigned", "AgentKey").Updates(mapUserJob).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update Assigned"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Assigned updated successfully",
		"data":    mapUserJob,
	})
}

func UpdateMapUserJobStatus(c *gin.Context) {
	var input struct {
		ID     uuid.UUID `json:"id" binding:"required"`     // ID ของ MapUserJob
		Status bool      `json:"status" binding:"required"` // สถานะใหม่
	}

	// ตรวจสอบความถูกต้องของ JSON Payload
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// ค้นหา MapUserJob ในฐานข้อมูล
	var mapUserJob users.MapUserJob
	if err := utils.DB.First(&mapUserJob, "id = ?", input.ID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"MapUserJob not found"})
		} else {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve MapUserJob"})
		}
		return
	}

	// อัปเดตเฉพาะฟิลด์ Status ของ MapUserJob
	if err := utils.DB.Model(&mapUserJob).Select("Status").Updates(mapUserJob).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update MapUserJob Status and Assigned"})
		return
	}

	// ตอบกลับด้วยข้อมูลที่อัปเดต
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "MapUserJob status updated successfully",
		"data":    mapUserJob,
	})
}

func UpdateMapUserJobStatusInternal(c *gin.Context, input struct {
	ID       uuid.UUID `json:"id"`
	Status   bool      `json:"status"`
	Assigned string    `json:"assigned"`
}) error {
	// ค้นหา MapUserJob ในฐานข้อมูล
	var mapUserJob users.MapUserJob
	if err := utils.DB.First(&mapUserJob, "id = ?", input.ID).Error; err != nil {
		return err
	}

	// อัปเดต Status และ Assigned
	mapUserJob.Status = input.Status
	mapUserJob.Assigned = input.Assigned
	if err := utils.DB.Model(&mapUserJob).Select("Status", "Assigned").Updates(mapUserJob).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update MapUserJob Status and Assigned"})
		return err
	}

	return nil
}
