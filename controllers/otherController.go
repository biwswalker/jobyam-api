package controllers

import (
	"job-connect-api/entity/other"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateOther handles the creation of a new other record
func CreateOther(c *gin.Context) {
	var newOther other.Other
	if err := c.ShouldBindJSON(&newOther); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user from context for CreatedBy field
	currentUser, exists := c.Get("currentUser")
	if exists {
		newOther.CreatedBy = currentUser.(string)
		newOther.UpdatedBy = currentUser.(string)
	}

	result, err := services.CreateOther(newOther)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.JSONResponse(c, http.StatusCreated, result)
}

// GetOthers handles retrieving all other records
func GetOthers(c *gin.Context) {
	result, err := services.GetOthers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	utils.JSONResponse(c, http.StatusOK, result)
}

// GetOtherByID handles retrieving an other record by ID
func GetOtherByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	result, err := services.GetOtherByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	utils.JSONResponse(c, http.StatusOK, result)
}

// GetOtherByKey handles retrieving an other record by key
func GetOtherByKey(c *gin.Context) {
	key := c.Param("key")

	result, err := services.GetOtherByKey(key)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	utils.JSONResponse(c, http.StatusOK, result)
}

// UpdateOther handles updating an other record
func UpdateOther(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var updatedOther other.Other
	if err := c.ShouldBindJSON(&updatedOther); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set ID from URL parameter
	updatedOther.ID = id

	// Get user from context for UpdatedBy field
	currentUser, exists := c.Get("currentUser")
	if exists {
		updatedOther.UpdatedBy = currentUser.(string)
	}

	result, err := services.UpdateOther(updatedOther)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	utils.JSONResponse(c, http.StatusOK, result)
}

// DeleteOther handles deleting an other record
func DeleteOther(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	err = services.DeleteOther(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Other deleted successfully"})
}
