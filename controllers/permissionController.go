package controllers

import (
	"net/http"
	"job-connect-api/entity/users"
	"job-connect-api/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// GetPermissions retrieves all permissions
func GetPermissions(c *gin.Context) {
	var permissions []users.Permission
	if err := utils.DB.Order("name ASC").Find(&permissions).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve permissions"})
		return
	}
	utils.JSONResponse(c, http.StatusOK, permissions)
}

// CreatePermission creates a new permission
func CreatePermission(c *gin.Context) {
	var input users.Permission
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}
	input.ID = uuid.New()
	input.Active = true
	if err := utils.DB.Create(&input).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create permission"})
		return
	}
	utils.JSONResponse(c, http.StatusCreated, input)
}

// UpdatePermission updates an existing permission
func UpdatePermission(c *gin.Context) {
	idStr := c.Param("id")
	permissionID, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid permission ID format"})
		return
	}
	var permission users.Permission
	if err := utils.DB.Where("id = ?", permissionID).First(&permission).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, []string{"Permission not found"})
		return
	}
	var input users.Permission
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}
	if err := utils.DB.Model(&permission).Updates(input).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update permission"})
		return
	}
	utils.JSONResponse(c, http.StatusOK, permission)
}

// DeletePermission deletes an existing permission
func DeletePermission(c *gin.Context) {
	idStr := c.Param("id")
	permissionID, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid permission ID format"})
		return
	}
	if err := utils.DB.Delete(&users.Permission{}, "id = ?", permissionID).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete permission"})
		return
	}
	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Permission deleted successfully"})
}

// GetRolePermissions lists permissions assigned to a role
func GetRolePermissions(c *gin.Context) {
	roleIDStr := c.Param("id")
	roleID, err := uuid.Parse(roleIDStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid role ID format"})
		return
	}
	var permissions []users.Permission
	if err := utils.DB.Table("permissions").
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ? AND permissions.active = true", roleID).
		Find(&permissions).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve permissions for role"})
		return
	}
	utils.JSONResponse(c, http.StatusOK, permissions)
}

// AssignPermissionsToRole assigns permissions to a role (replaces all existing)
func AssignPermissionsToRole(c *gin.Context) {
	roleIDStr := c.Param("id")
	roleID, err := uuid.Parse(roleIDStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid role ID format"})
		return
	}
	var req struct {
		PermissionIDs []uuid.UUID `json:"permission_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}
	tx := utils.DB.Begin()
	if err := tx.Where("role_id = ?", roleID).Delete(&users.RolePermission{}).Error; err != nil {
		tx.Rollback()
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to clear old permissions"})
		return
	}
	for _, permID := range req.PermissionIDs {
		rp := users.RolePermission{RoleID: roleID, PermissionID: permID}
		if err := tx.Create(&rp).Error; err != nil {
			tx.Rollback()
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to assign permission"})
			return
		}
	}
	if err := tx.Commit().Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to commit permissions"})
		return
	}
	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Permissions assigned to role"})
}

// RemovePermissionFromRole removes a permission from a role
func RemovePermissionFromRole(c *gin.Context) {
	roleIDStr := c.Param("id")
	permIDStr := c.Param("permission_id")
	roleID, err := uuid.Parse(roleIDStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid role ID format"})
		return
	}
	permID, err := uuid.Parse(permIDStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid permission ID format"})
		return
	}
	if err := utils.DB.Where("role_id = ? AND permission_id = ?", roleID, permID).Delete(&users.RolePermission{}).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to remove permission from role"})
		return
	}
	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Permission removed from role"})
}
