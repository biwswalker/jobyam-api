package controllers

import (
	"job-connect-api/entity/users"
	"job-connect-api/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GetRoles retrieves all roles with user counts
func GetRoles(c *gin.Context) {
	var roles []users.Role

	// Get all roles ordered by name ascending
	if err := utils.DB.Order("name ASC").Find(&roles).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve roles"})
		return
	}

	// Format the response to match the required structure
	formattedRoles := make([]map[string]interface{}, 0, len(roles))
	for _, role := range roles {
		// Count users with this role
		var userCount int64
		if err := utils.DB.Model(&users.User{}).Where("role_id = ?", role.ID).Count(&userCount).Error; err != nil {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to count users for role"})
			return
		}

		formattedRoles = append(formattedRoles, map[string]interface{}{
			"id":        role.ID,
			"name":      role.Name,
			"status":    role.Status,
			"userCount": userCount,
		})
	}

	// Return roles with user counts
	utils.JSONResponse(c, http.StatusOK, formattedRoles)
}

// CreateRole creates a new role
func CreateRole(c *gin.Context) {
	var input users.Role

	// Bind JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	// Generate new UUID
	input.ID = uuid.New()

	// Set default values
	input.Status = true

	// Create role in database
	if err := utils.DB.Create(&input).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create role"})
		return
	}

	// Format the response to match the required structure
	formattedRole := map[string]interface{}{
		"id":     input.ID,
		"name":   input.Name,
		"status": input.Status,
	}

	// Return created role
	utils.JSONResponse(c, http.StatusCreated, formattedRole)
}

// UpdateRole updates an existing role
func UpdateRole(c *gin.Context) {
	// Get role ID from URL parameter
	idStr := c.Param("id")
	roleID, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid role ID format"})
		return
	}

	// Find role in database
	var role users.Role
	if err := utils.DB.Where("id = ?", roleID).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Role not found"})
		} else {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve role"})
		}
		return
	}

	// Bind JSON input
	var input users.Role
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	// Update role
	if err := utils.DB.Model(&role).Updates(input).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update role"})
		return
	}

	// Reload role to get updated data
	if err := utils.DB.Where("id = ?", roleID).First(&role).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve updated role"})
		return
	}

	// Format the response to match the required structure
	formattedRole := map[string]interface{}{
		"id":     role.ID,
		"name":   role.Name,
		"status": role.Status,
	}

	// Return updated role
	utils.JSONResponse(c, http.StatusOK, formattedRole)
}

// DeleteRole deletes an existing role
func DeleteRole(c *gin.Context) {
	// Get role ID from URL parameter
	idStr := c.Param("id")
	roleID, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid role ID format"})
		return
	}

	// Check if role exists
	var role users.Role
	if err := utils.DB.Where("id = ?", roleID).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Role not found"})
		} else {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve role"})
		}
		return
	}

	// Check if role is being used by any users
	var count int64
	if err := utils.DB.Model(&users.User{}).Where("role_id = ?", roleID).Count(&count).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to check if role is in use"})
		return
	}

	if count > 0 {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Cannot delete role that is assigned to users"})
		return
	}

	// Delete role
	if err := utils.DB.Delete(&role).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete role"})
		return
	}

	// Return success message
	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Role deleted successfully"})
}
