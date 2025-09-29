package controllers

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"job-connect-api/entity/logs"
	"job-connect-api/services"
	"job-connect-api/utils"

	"github.com/gin-gonic/gin"
)

func CreateLog(ctx *gin.Context) {
	// Parse request body
	var logData logs.AdminLogs
	if err := ctx.ShouldBindJSON(&logData); err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Create log entry
	if err := services.CreateLog(&logData); err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": "Failed to create log"})
		return
	}

	utils.JSONResponse(ctx, http.StatusCreated, logData)
}

func GetLogByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, "Invalid log ID")
		return
	}

	log, err := services.GetLogByID(uint(id))
	if err != nil {
		utils.JSONResponse(c, http.StatusNotFound, "Log not found")
		return
	}

	utils.JSONResponse(c, http.StatusOK, log)
}

// AdminLogsResponse represents the response structure for admin logs with user information
type AdminLogsResponse struct {
	ID           string    `json:"id"`
	UserID       string    `json:"userId"`
	UserName     string    `json:"userName"`
	ActionType   string    `json:"actionType"`
	ActionDetail string    `json:"actionDetail,omitempty"`
	IPAddress    string    `json:"ipAddress,omitempty"`
	Device       string    `json:"device,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"createdAt"`
}

func GetLogs(ctx *gin.Context) {
	// Parse query parameters with defaults
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	search := ctx.Query("search") // General search term
	userId := ctx.Query("userId")
	actionType := ctx.Query("actionType")
	status := logs.LogStatus(ctx.Query("status"))
	ipAddress := ctx.Query("ipAddress")
	device := ctx.Query("device")
	actionDetail := ctx.Query("actionDetail")
	startDateStr := ctx.Query("startDate")
	endDateStr := ctx.Query("endDate")

	// Ensure valid page and limit values
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 10000 {
		limit = 10
	}

	logList, total, err := services.GetLogs(page, limit, search, userId, actionType, status, ipAddress, device, actionDetail, startDateStr, endDateStr)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch logs",
			"details": err.Error(),
		})
		return
	}

	totalPages := (int(total) + limit - 1) / limit

	// Convert to response format with user name
	responseData := make([]AdminLogsResponse, len(logList))
	for i, log := range logList {
		responseData[i] = AdminLogsResponse{
			ID:           log.ID.String(),
			UserID:       log.Username,
			UserName:     log.UserName,
			ActionType:   log.ActionType,
			ActionDetail: log.ActionDetail,
			IPAddress:    log.IPAddress,
			Device:       log.Device,
			Status:       string(log.Status),
			CreatedAt:    log.CreatedAt,
		}
	}

	utils.JSONResponse(ctx, http.StatusOK, gin.H{
		"data": responseData,
		"pagination": gin.H{
			"currentPage":  page,
			"totalPages":   totalPages,
			"totalItems":   total,
			"itemsPerPage": limit,
		},
	})
}

func UpdateLog(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": "Invalid log ID"})
		return
	}

	// Get existing log
	log, err := services.GetLogByID(uint(id))
	if err != nil {
		utils.JSONResponse(ctx, http.StatusNotFound, "Log not found")
		return
	}

	// Parse request body
	var updateData logs.AdminLogs
	if err := ctx.ShouldBindJSON(&updateData); err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Update fields
	if updateData.ActionDetail != "" {
		log.ActionDetail = updateData.ActionDetail
	}
	if updateData.Status != "" {
		log.Status = updateData.Status
	}

	if err := services.UpdateLog(log); err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": "Failed to update log"})
		return
	}

	utils.JSONResponse(ctx, http.StatusOK, log)
}

func DeleteLog(ctx *gin.Context) {
	// Get log ID from URL parameter
	idParam := ctx.Param("id")
	logID, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": "Invalid log ID"})
		return
	}

	// Delete log
	if err := services.DeleteLog(uint(logID)); err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": "Failed to delete log"})
		return
	}

	utils.JSONResponse(ctx, http.StatusOK, gin.H{"message": "Log deleted successfully"})
}

// ExportLog exports logs to CSV
func ExportLog(ctx *gin.Context) {
	// Get query parameters with default values
	search := ctx.Query("search")
	username := ctx.Query("username")
	actionType := ctx.Query("actionType")
	statusStr := ctx.Query("status")
	ipAddress := ctx.Query("ipAddress")
	device := ctx.Query("device")
	actionDetail := ctx.Query("actionDetail")
	startDate := ctx.Query("startDate")
	endDate := ctx.Query("endDate")

	// Convert status string to LogStatus
	var status logs.LogStatus
	if statusStr != "" {
		status = logs.LogStatus(statusStr)
		// Validate that the status is one of the allowed values
		if status != logs.Success && status != logs.Failed && status != logs.Warning {
			utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": "Invalid status value. Must be one of: Success, Failed, Warning"})
			return
		}
	}

	// Get all logs without pagination for export
	logs, _, err := services.GetLogs(1, 500000, search, username, actionType, status, ipAddress, device, actionDetail, startDate, endDate)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": "Failed to retrieve logs"})
		return
	}

	// Set headers for file download with UTF-8 BOM for Excel
	ctx.Writer.Header().Set("Content-Type", "text/csv; charset=utf-8")
	ctx.Writer.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+time.Now().Format("log_export_20060102_150405")+".csv")

	// Add UTF-8 BOM for Excel
	ctx.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	// Create CSV writer with comma as delimiter
	writer := csv.NewWriter(ctx.Writer)
	writer.Comma = ','
	defer writer.Flush()

	// Write CSV header in Thai
	header := []string{
		"ลำดับที่",
		"ชื่อผู้ใช้",
		"ประเภทการดำเนินการ",
		"รายละเอียด",
		"ที่อยู่ IP",
		"อุปกรณ์",
		"สถานะ",
		"วันที่ดำเนินการ",
	}

	if err := writer.Write(header); err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": "ไม่สามารถสร้างหัวข้อไฟล์ CSV ได้"})
		return
	}

	// Write log data
	for index, log := range logs {
		// Convert status to Thai
		statusThai := string(log.Status)
		switch log.Status {
		case "Success":
			statusThai = "สำเร็จ"
		case "Failed":
			statusThai = "ล้มเหลว"
		case "Warning":
			statusThai = "คำเตือน"
		}

		// Format datetime to Thai format (DD/MM/YYYY HH:MM:SS)
		createdAtThai := log.CreatedAt.In(time.FixedZone("Asia/Bangkok", 7*60*60)).Format("02/01/2006 15:04:05")

		// Prepare row data with proper handling for empty values
		row := []string{
			strconv.Itoa(index + 1), // ลำดับที่
			log.Username,            // ชื่อผู้ใช้
			log.ActionType,          // ประเภทการดำเนินการ
			log.ActionDetail,        // รายละเอียด
			log.IPAddress,           // ที่อยู่ IP
			log.Device,              // อุปกรณ์
			statusThai,              // สถานะ (แปลงเป็นภาษาไทย)
			createdAtThai,           // วันที่ดำเนินการ (รูปแบบไทย)
		}

		if err := writer.Write(row); err != nil {
			utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": "Failed to write CSV data"})
			return
		}
	}
}
