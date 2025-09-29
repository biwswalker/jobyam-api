package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"job-connect-api/entity/KeyMobilePackage"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"
	"time"
)

// DeviceRegistrationRequest represents the request body for device registration
// @Summary Register Device Token
// @Description Register device token for push notifications
// @Tags Users
// @Accept json
// @Produce json
// @Param deviceToken body DeviceRegistrationRequest true "Device token registration data"
// @Success 200 {object} models.KeyMobileModel
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /users/register/device [post]
func RegisterDeviceToken(c *gin.Context) {
	var req DeviceRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Validate required fields
	if req.UserID == uuid.Nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	// Create a new KeyMobileService instance
	service := services.NewKeyMobileService(utils.DB)

	// Create a new key mobile record
	keyMobile := &keyMobilePackage.KeyMobileModel{
		ID:        uuid.New(),
		UserID:    req.UserID,
		KeyAndroid: req.AndroidToken,
		KeyIOS:     req.IOSToken,
		CreatedAt: time.Now(),
	}

	// Create or update the record
	err := service.CreateKeyMobile(keyMobile)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to register device token"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, keyMobile)
}

// DeviceRegistrationRequest represents the request body for device registration
type DeviceRegistrationRequest struct {
	UserID      uuid.UUID `json:"user_id" binding:"required"`
	AndroidToken string    `json:"android_token"`
	IOSToken    string    `json:"ios_token"`
}
