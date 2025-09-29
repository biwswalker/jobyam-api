package controllers

import (
	"net/http"
	"time"

	"job-connect-api/entity/logs"
	"job-connect-api/services"
	"job-connect-api/utils"

	"github.com/gin-gonic/gin"
)

func MatchUser(c *gin.Context) {
	results, total, err := services.GetMapUserJob(c)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	// Return results with pagination metadata
	response := map[string]interface{}{
		"data":  results,
		"total": total,
		"page":  c.DefaultQuery("page", "1"),
		"limit": c.DefaultQuery("limit", "10"),
	}

	utils.JSONResponse(c, http.StatusOK, response)
}

func MatchUserId(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"user_id is required"})
		services.CreateLog(&logs.AdminLogs{
			Username:   userID,
			ActionType: utils.ActionApplicantDetails,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userID,
				"error":   "user_id is required",
				"message": "Failed to retrieve map user job",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		return
	}

	results, err := services.GetMapUserJobByUserId(c, userID)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID,
			ActionType: utils.ActionApplicantDetails,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userID,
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
		ActionType: utils.ActionApplicantDetails,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  userID,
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
