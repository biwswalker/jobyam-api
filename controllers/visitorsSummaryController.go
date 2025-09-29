package controllers

import (
	"job-connect-api/models"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetAllVisitorsSummary(c *gin.Context) {
	results, err := services.GetAllVisitorsSummary()
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}
	utils.JSONResponse(c, http.StatusOK, results)
}

func GetVisitorsSummaryByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid UUID"})
		return
	}
	result, err := services.GetVisitorsSummaryByID(id)
	if err != nil {
		utils.JSONResponse(c, http.StatusNotFound, []string{err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func CreateVisitorsSummary(c *gin.Context) {
	var req struct {
		Key string `json:"key" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}
	if req.Key != "web" && req.Key != "app" {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid key, must be 'web' or 'app'"})
		return
	}
	if err := services.IncrementVisitorsSummary(req.Key); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update visitors summary"})
		return
	}
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "visitors summary successfully",
	})
}

func UpdateVisitorsSummary(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid UUID"})
		return
	}
	var input models.VisitorsSummary
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}
	if err := services.UpdateVisitorsSummary(id, &input); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}
	utils.JSONResponse(c, http.StatusOK, gin.H{"data": input})
}

func DeleteVisitorsSummary(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid UUID"})
		return
	}

	// Delete the job
	if err := services.DeleteVisitorsSummary(id); err != nil {
		if err == utils.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Visitors summary not found"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete visitors summary"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Visitors summary deleted successfully"})
}
