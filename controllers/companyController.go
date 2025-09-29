package controllers

import (
	"job-connect-api/entity/jobs"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetCompany(c *gin.Context) {
	// Check if ID is provided in query parameters
	idStr := c.Query("id")
	if idStr != "" {
		// Parse UUID
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid company ID format"})
			return
		}

		company, err := services.GetCompanyByID(id)
		if err != nil {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Company not found"})
			return
		}

		utils.JSONResponse(c, http.StatusOK, company)
		return
	}

	companies, err := services.GetAllCompanies()
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve companies"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, companies)
}

func GetCompanyByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid company ID format"})
		return
	}
	var company jobs.Company
	if err := utils.DB.First(&company, "id = ?", id).Error; err != nil {
		utils.JSONResponse(nil, http.StatusNotFound, []string{"Company not found"})
		return
	}
	utils.JSONResponse(c, http.StatusOK, company)
}

func SelectCompany(c *gin.Context) {
	type Company struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	var companies []Company
	if err := utils.DB.Order("name ASC").Where("status = ?", true).Find(&companies).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to fetch companies"})
		return
	}
	utils.JSONResponse(c, http.StatusOK, companies)
}
