package controllers

import (
	"encoding/json"
	"job-connect-api/entity/logs"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateNotification handles the creation of a new notification
func CreateNotification(c *gin.Context, userID uuid.UUID, planMasterID uuid.UUID, companyID uuid.UUID, detail string, ntype string, createdBy string, title string) error {

	hub := services.HubInstance

	userIDStr := userID.String()

	wsMessage := map[string]interface{}{
		"type": "NEW_NOTIFICATION",
		"data": map[string]interface{}{
			"title":   title,
			"detail":  detail,
			"userID":  userIDStr,
			"planID":  planMasterID.String(),
			"message": detail,
		},
	}

	messageBytes, _ := json.Marshal(wsMessage)
	hub.SendMessageToUser(userIDStr, string(messageBytes))
	keyMobileService := services.NewKeyMobileService(utils.DB)
	keyMobileService.SendNotificationToUser(userID, title, detail, nil)

	return services.CreateNotification(userID, planMasterID, companyID, detail, ntype, createdBy, title)
}

func CreateNotificationAdmin(c *gin.Context, userID uuid.UUID, detail string, ntype string, createdBy string, title string) error {

	hub := services.HubInstance // ใช้ตัว global ที่มี client เชื่อมต่อแล้ว

	// 2) เมื่อสร้างเสร็จ => ส่งข้อความผ่าน WS (UserID ต้องเป็น string หรืออะไรก็ตามที่ Hub คุณรองรับ)
	//    สมมติว่า userID เป็น uuid.UUID ต้องแปลงเป็น string
	userIDStr := userID.String()

	// ตัวอย่างการเตรียม JSON message
	// (server จะส่ง type = ALL_NOTI_ADMIN เพื่อให้ฝั่ง React handle onmessage แล้ว refresh เอง)
	wsMessage := map[string]interface{}{
		"type": "ALL_NOTI_ADMIN",
		"data": map[string]interface{}{
			"title":   title,
			"detail":  detail,
			"userID":  userIDStr,
			"planID":  "",
			"message": detail,
		},
	}

	// แปลง map เป็น JSON
	messageBytes, _ := json.Marshal(wsMessage)

	// เรียก HubInstance ส่งข้อความ (unicast) ถึง user
	hub.SendMessageToAdmins(string(messageBytes))

	return nil
}

func CreateNotificationApi(c *gin.Context) {
	var input struct {
		UserID       string `json:"userID" binding:"required"`
		PlanMasterID string `json:"planMasterID" binding:"required"`
		Title        string `json:"title" binding:"required"`
		Message      string `json:"message" binding:"required"`
		Type         string `json:"type" binding:"required"`
		CreatedBy    string `json:"createdBy" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.CreatedBy,
			ActionType: utils.ActionCreateNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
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

	userID, err := uuid.Parse(input.UserID)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.CreatedBy,
			ActionType: utils.ActionCreateNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Invalid UserID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid UserID"})
		return
	}

	planMasterID, err := uuid.Parse(input.PlanMasterID)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.CreatedBy,
			ActionType: utils.ActionCreateNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Invalid PlanMasterID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid PlanMasterID"})
		return
	}

	if err := services.CreateNotification(userID, planMasterID, uuid.Nil, input.Message, input.Type, input.CreatedBy, input.Title); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.CreatedBy,
			ActionType: utils.ActionCreateNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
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
		Username:   input.CreatedBy,
		ActionType: utils.ActionCreateNotification,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  input,
			"response": "Notification created successfully",
			"message":  "Notification created successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})
	utils.JSONResponse(c, http.StatusCreated, gin.H{
		"message": "Notification created successfully",
	})
}

func CreateNotificationToUsersApi(c *gin.Context) {
	var input struct {
		UserID    string `json:"userID" binding:"required"`
		Title     string `json:"title" binding:"required"`
		Message   string `json:"message" binding:"required"`
		Type      string `json:"type" binding:"required"`
		CreatedBy string `json:"createdBy" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.CreatedBy,
			ActionType: utils.ActionCreateNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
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

	userID, err := uuid.Parse(input.UserID)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.CreatedBy,
			ActionType: utils.ActionCreateNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Invalid UserID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid UserID"})
		return
	}

	if err := CreateNotification(c, userID, uuid.Nil, uuid.Nil, input.Message, input.Type, input.CreatedBy, input.Title); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.CreatedBy,
			ActionType: utils.ActionCreateNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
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
		Username:   input.CreatedBy,
		ActionType: utils.ActionCreateNotification,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": input,
			"message": "Notification created successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})

	utils.JSONResponse(c, http.StatusCreated, gin.H{
		"message": "Notification created successfully",
	})
}

// GetNotificationsWithPagination retrieves notifications with limit, offset, and total count
func GetNotificationsWithPagination(c *gin.Context) {
	userID := c.Query("user")

	// Get limit and offset from query parameters
	limitParam := c.DefaultQuery("limit", "10000")
	offsetParam := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitParam)
	if err != nil || limit <= 0 {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID,
			ActionType: utils.ActionNotify,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userID,
				"error":   err.Error(),
				"message": "Invalid limit value",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid limit value"})
		return
	}

	offset, err := strconv.Atoi(offsetParam)
	if err != nil || offset < 0 {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID,
			ActionType: utils.ActionNotify,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userID,
				"error":   err.Error(),
				"message": "Invalid offset value",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid offset value"})
		return
	}

	result, err := services.GetNotificationsWithPagination(userID, limit, offset)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID,
			ActionType: utils.ActionNotify,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userID,
				"error":   err.Error(),
				"message": "Failed to retrieve notifications",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve notifications"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userID,
		ActionType: utils.ActionNotify,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  userID,
			"response": result,
			"message":  "Notifications retrieved successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	utils.JSONResponse(c, http.StatusOK, result)
}

// UpdateNotificationIsRead updates the IsRead status of a notification by its ID
// GetNotiByRole API ดึง notification ตาม role
func GetNotiByRole(c *gin.Context) {
	role := c.Query("role")
	userIDStr := c.Query("user_id")
	companyIDStr := c.Query("company_id")
	jobManpowerIDStr := c.Query("job_manpower_id")

	var userID, companyID, jobManpowerID uuid.UUID
	var err error

	if userIDStr != "" {
		userID, err = uuid.Parse(userIDStr)
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   userIDStr,
				ActionType: utils.ActionGetNotification,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": userIDStr,
					"error":   err.Error(),
					"message": "Invalid user_id",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
			})
			utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid user_id"})
			return
		}
	}
	if companyIDStr != "" {
		companyID, err = uuid.Parse(companyIDStr)
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   userIDStr,
				ActionType: utils.ActionGetNotification,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": userIDStr,
					"error":   err.Error(),
					"message": "Invalid company_id",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
			})
			utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid company_id"})
			return
		}
	}
	if jobManpowerIDStr != "" {
		jobManpowerID, err = uuid.Parse(jobManpowerIDStr)
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   userIDStr,
				ActionType: utils.ActionGetNotification,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": userIDStr,
					"error":   err.Error(),
					"message": "Invalid job_manpower_id",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
			})
			utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid job_manpower_id"})
			return
		}
	}

	results, err := services.GetNotificationsByRole(role, userID, companyID, jobManpowerID)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userIDStr,
			ActionType: utils.ActionGetNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userIDStr,
				"error":   err.Error(),
				"message": "Failed to retrieve notifications",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve notifications: " + err.Error()})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userIDStr,
		ActionType: utils.ActionGetNotification,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  userIDStr,
			"response": results,
			"message":  "Success to retrieve notifications",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	utils.JSONResponse(c, http.StatusOK, results)
}

func UpdateNotificationIsRead(c *gin.Context) {
	idParam := c.Param("id")

	id, err := uuid.Parse(idParam)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionReadNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Invalid notification ID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid notification ID"})
		return
	}

	if err := services.UpdateNotificationIsRead(id); err != nil {
		if err.Error() == "notification not found" {
			services.CreateLog(&logs.AdminLogs{
				Username:   idParam,
				ActionType: utils.ActionReadNotification,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": idParam,
					"error":   err.Error(),
					"message": "Notification not found",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
			})
			utils.JSONResponse(c, http.StatusNotFound, []string{"Notification not found"})
			return
		}

		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionReadNotification,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Failed to update notification",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update notification"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   idParam,
		ActionType: utils.ActionReadNotification,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": idParam,
			"response": gin.H{
				"message": "Notification updated successfully",
			},
			"message": "Notification updated successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Notification updated successfully",
	})
}
