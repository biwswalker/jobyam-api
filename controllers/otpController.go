package controllers

import (
	"encoding/json"
	"net/http"
	"os"

	"job-connect-api/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
)

// RequestOTP handles OTP requests
func RequestOTP(c *gin.Context) {
	client := resty.New()

	// // Extract phone number from the request body
	var request struct {
		PhoneNumber string `json:"msisdn" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// // Make the OTP request
	resp, err := client.R().
		SetFormData(map[string]string{
			"key":    os.Getenv("otp.request.key"),
			"secret": os.Getenv("otp.request.secret"),
			"msisdn": request.PhoneNumber,
		}).
		Post(os.Getenv("otp.request.url"))

	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to request OTP"})
		return
	}

	var responseBody struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(resp.Body(), &responseBody); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to parse OTP response"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"token": responseBody.Token})
	// utils.JSONResponse(c, http.StatusOK, gin.H{"token": "ABC123LKJ"})
}

// VerifyOTP handles OTP verification
func VerifyOTP(c *gin.Context) {
	client := resty.New()

	// Extract token and pin from the request body
	var request struct {
		Token string `json:"token" binding:"required"`
		Pin   string `json:"pin" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// Make the OTP verification request
	resp, err := client.R().
		SetFormData(map[string]string{
			"key":    os.Getenv("otp.verify.key"),
			"secret": os.Getenv("otp.verify.secret"),
			"token":  request.Token,
			"pin":    request.Pin,
		}).
		Post(os.Getenv("otp.verify.url"))

	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to verify OTP"})
		return
	}

	// // Parse the response body into a Go struct
	var responseBody map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &responseBody); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to parse OTP response"})
		return
	}
	// Extract the "message" from the errors
	var errorMessage string
	if errorsArr, ok := responseBody["errors"].([]interface{}); ok && len(errorsArr) > 0 {
		if firstError, ok := errorsArr[0].(map[string]interface{}); ok {
			if msg, ok := firstError["message"].(string); ok {
				errorMessage = msg
			}
		}
	}

	if errorMessage != "" {
		utils.JSONResponse(c, http.StatusOK, gin.H{"status": "failed", "message": errorMessage})
		return
	}
	utils.JSONResponse(c, http.StatusOK, responseBody)

	// utils.JSONResponse(c, http.StatusOK, gin.H{"status": "success"})
}
