package controllers

import (
	"job-connect-api/entity/activityLog"
	"job-connect-api/models"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// AddOrUpdateActivityLogController เพิ่มหรืออัปเดตข้อมูลใน activity_logs
func AddOrUpdateActivityLogController(c *gin.Context) {
	var request models.ActivityLogRequestModel

	// รับข้อมูลจาก JSON Payload
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// แปลงข้อมูลจาก models.ActivityLogRequestModel เป็น activityLog.ActivityLogRequest
	activityDate, err := time.Parse("2006-01-02", request.ActivityDate)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid date format for activityDate. Expected format: YYYY-MM-DD"})
		return
	}

	// สร้าง entity object
	activityLogRequest := activityLog.ActivityLogRequest{
		ActivityDate: activityDate,
		Category:     request.Category,
		Count:        request.Count,
		CreatedAt:    request.CreatedAt,
		UpdatedAt:    request.UpdatedAt,
	}

	// เรียกใช้ Service
	if err := services.AddOrUpdateActivityLog(activityLogRequest); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	// ตอบกลับเมื่อสำเร็จ
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Activity log added or updated successfully",
	})
}

// GetActivityStatsController ดึงข้อมูลสถิติของกิจกรรมตามวันที่และประเภท
func GetActivityStatsController(c *gin.Context) {
	// รับพารามิเตอร์จาก URL
	startDate := c.Query("startDate") // รูปแบบ YYYY-MM-DD
	endDate := c.Query("endDate")     // รูปแบบ YYYY-MM-DD

	// ตรวจสอบว่ามีการส่ง startDate และ endDate หรือไม่
	if startDate == "" || endDate == "" {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"startDate and endDate parameters are required in format YYYY-MM-DD"})
		return
	}

	// เรียกใช้ Service
	result, err := services.GetActivityStatsService(startDate, endDate)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	// ตอบกลับข้อมูล
	utils.JSONResponse(c, http.StatusOK, result)
}

// DeleteActivityLogController ลบข้อมูลใน activity_logs
func DeleteActivityLogController(c *gin.Context) {
	id := c.Param("id") // รับ ID จาก URL

	// เรียกใช้ Service
	if err := services.DeleteActivityLogService(id); err != nil {
		if err.Error() == "Record not found" {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Activity log not found"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	// ตอบกลับเมื่อสำเร็จ
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Activity log deleted successfully",
	})
}

// GetActivityLogByIDController ดึงข้อมูลกิจกรรมตาม ID
func GetActivityLogByIDController(c *gin.Context) {
	id := c.Param("id") // รับ ID จาก URL

	// เรียกใช้ Service
	result, err := services.GetActivityLogByIDService(id)
	if err != nil {
		if err.Error() == "Record not found" {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Activity log not found"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	// ตอบกลับข้อมูล
	utils.JSONResponse(c, http.StatusOK, result)
}
