package controllers

import (
	"job-connect-api/entity/logs"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type JobTopTen struct {
	Interested int    `json:"Interested"`
	Title      string `json:"title"`
	TitleMedia string `json:"title_media"`
}

type DashboardSummary struct {
	Applicants      int         `json:"Applicants"`
	Activity        int         `json:"activity"`
	ActivityDelayed int         `json:"activityDelayed"`
	ActivitySuccess int         `json:"activitySuccess"`
	JobTopTen       []JobTopTen `json:"jobTopTen"`
}

// GetDashboardSummary handles GET /dashboard
func GetDashboardSummary(c *gin.Context) {
	role := c.Query("role")
	userID := c.Query("user_id")

	summary, err := services.GetDashboardSummary(role, userID)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID,
			ActionType: utils.ActionGetDashboard,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userID,
				"error":   err.Error(),
				"message": "Failed to get dashboard summary",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	jobTopTen, err := services.GetJobTopTen(role, userID)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID,
			ActionType: utils.ActionGetDashboard,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userID,
				"error":   err.Error(),
				"message": "Failed to get job top ten",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}
	summary.JobTopTen = jobTopTen

	services.CreateLog(&logs.AdminLogs{
		Username:   userID,
		ActionType: utils.ActionGetDashboard,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  userID,
			"response": summary,
			"message":  "Success to get dashboard summary",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})

	c.JSON(http.StatusOK, gin.H{
		"code":   200,
		"status": "OK",
		"data":   summary,
	})
}
