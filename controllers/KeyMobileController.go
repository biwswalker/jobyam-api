package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"job-connect-api/services"
	"job-connect-api/utils"
)

// UpdateKeyMobileByUserID godoc
// @Summary Update key mobile for a specific user
// @Description Update key mobile record for a specific user, or create one if it doesn't exist
// @Tags key-mobile
// @Accept json
// @Produce json
// @Param userId path string true "User ID in UUID format"
// @Param request body KeyMobileUpdateRequest true "Key mobile update data"
// @Success 200 {object} KeyMobileResponse "Successfully updated"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "User not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /users/{userId}/key-mobile [put]
func UpdateKeyMobileByUserID(ctx *gin.Context) {
	// 1. รับ user ID จาก URL parameter
	userIDStr := ctx.Param("userId")

	// 2. ตรวจสอบความถูกต้องของ user ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, []string{"Invalid user ID format"})
		return
	}

	// 3. รับข้อมูลจาก request body
	var request struct {
		KeyAndroid string `json:"keyAndroid" binding:"required"`
		KeyIOS     string `json:"keyIOS" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, []string{"Invalid request format: " + err.Error()})
		return
	}

	keyMobileService := services.NewKeyMobileService(utils.DB)
	// 4. เรียกใช้ service เพื่ออัพเดทข้อมูล
	result, err := keyMobileService.UpdateKeyMobileByUserID(userID, request.KeyAndroid, request.KeyIOS)
	if err != nil {
		// 5. ตรวจสอบประเภทของ error และส่งกลับ response ที่เหมาะสม
		switch err.Error() {
		case "user not found":
			utils.JSONResponse(ctx, http.StatusNotFound, []string{"User not found"})
		case "user ID is required":
			utils.JSONResponse(ctx, http.StatusBadRequest, []string{"User ID is required"})
		default:
			utils.JSONResponse(ctx, http.StatusInternalServerError, []string{"Failed to update key mobile: " + err.Error()})
		}
		return
	}

	// 6. ส่งข้อมูลที่อัพเดทแล้วกลับไป
	response := gin.H{
		"id":         result.ID,
		"userId":     result.UserID,
		"keyAndroid": result.KeyAndroid,
		"keyIOS":     result.KeyIOS,
		"createdAt":  result.CreatedAt,
	}

	utils.JSONResponse(ctx, http.StatusOK, response)
}

// GetKeyMobileByUserID godoc
// @Summary Get key mobile for a specific user
// @Description Get key mobile record for a specific user
// @Tags key-mobile
// @Accept json
// @Produce json
// @Param userId path string true "User ID in UUID format"
// @Success 200 {object} KeyMobileResponse "Successfully retrieved"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "User not found or key mobile record not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /users/{userId}/key-mobile [get]
func GetKeyMobileByUserID(ctx *gin.Context) {
	// 1. รับ user ID จาก URL parameter
	userIDStr := ctx.Param("userId")

	// 2. ตรวจสอบความถูกต้องของ user ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, []string{"Invalid user ID format"})
		return
	}

	keyMobileService := services.NewKeyMobileService(utils.DB)
	// 3. เรียกใช้ service เพื่อดึงข้อมูล
	result, err := keyMobileService.GetKeyMobileByUserID(userID)
	if err != nil {
		// 4. ตรวจสอบประเภทของ error และส่งกลับ response ที่เหมาะสม
		switch err.Error() {
		case "user not found":
			utils.JSONResponse(ctx, http.StatusNotFound, []string{"User not found"})
		case "key mobile record not found for this user":
			utils.JSONResponse(ctx, http.StatusNotFound, []string{"Key mobile record not found for this user"})
		case "user ID is required":
			utils.JSONResponse(ctx, http.StatusBadRequest, []string{"User ID is required"})
		default:
			utils.JSONResponse(ctx, http.StatusInternalServerError, []string{"Failed to get key mobile: " + err.Error()})
		}
		return
	}

	// 5. ส่งข้อมูลกลับไป
	response := gin.H{
		"id":         result.ID,
		"userId":     result.UserID,
		"keyAndroid": result.KeyAndroid,
		"keyIOS":     result.KeyIOS,
		"createdAt":  result.CreatedAt,
	}

	utils.JSONResponse(ctx, http.StatusOK, response)
}
