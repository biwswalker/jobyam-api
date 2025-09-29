package services

import (
	"fmt"
	"job-connect-api/entity/users"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleService handles business logic for roles
type RoleService struct {
	DB *gorm.DB
}

// NewRoleService creates a new role service instance
func NewRoleService(db *gorm.DB) *RoleService {
	return &RoleService{
		DB: db,
	}
}

// GetRoleWithPermissions retrieves a role with its permissions
func (s *RoleService) GetRoleWithPermissions(roleID uuid.UUID) (*users.Role, []users.Permission, error) {
	// Find the role
	var role users.Role
	if err := s.DB.Where("id = ?", roleID).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, fmt.Errorf("role not found")
		}
		return nil, nil, fmt.Errorf("error retrieving role: %w", err)
	}

	// Get permissions for the role
	var permissions []users.Permission
	if err := s.DB.
		Table("permissions").
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ? AND permissions.active = true", roleID).
		Find(&permissions).Error; err != nil {
		return &role, nil, fmt.Errorf("error retrieving permissions: %w", err)
	}

	return &role, permissions, nil
}

// AssignPermissionsToRole assigns permissions to a role
func (s *RoleService) AssignPermissionsToRole(roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	// Check if role exists
	var role users.Role
	if err := s.DB.Where("id = ?", roleID).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("role not found")
		}
		return fmt.Errorf("error retrieving role: %w", err)
	}

	// Start a transaction
	tx := s.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Remove existing permissions
	if err := tx.Where("role_id = ?", roleID).Delete(&users.RolePermission{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("error removing existing permissions: %w", err)
	}

	// Add new permissions
	for _, permID := range permissionIDs {
		rolePermission := users.RolePermission{
			RoleID:       roleID,
			PermissionID: permID,
		}
		if err := tx.Create(&rolePermission).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("error assigning permission: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}

	return nil
}

// GetAllRolesWithPermissions retrieves all roles with their permissions
func (s *RoleService) GetAllRolesWithPermissions() ([]map[string]interface{}, error) {
	// Get all roles
	var roles []users.Role
	if err := s.DB.Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("error retrieving roles: %w", err)
	}

	// Prepare result
	result := make([]map[string]interface{}, 0, len(roles))

	// For each role, get permissions
	for _, role := range roles {
		// Get permissions for the role
		var permissions []users.Permission
		if err := s.DB.
			Table("permissions").
			Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
			Where("role_permissions.role_id = ? AND permissions.active = true", role.ID).
			Find(&permissions).Error; err != nil {
			return nil, fmt.Errorf("error retrieving permissions for role %s: %w", role.ID, err)
		}

		// Extract permission names
		permissionNames := make([]string, len(permissions))
		for i, perm := range permissions {
			permissionNames[i] = perm.Name
		}

		// Create role with permissions
		roleWithPermissions := map[string]interface{}{
			"id":          role.ID,
			"name":        role.Name,
			"status":      role.Status,
			"permissions": permissionNames,
		}

		result = append(result, roleWithPermissions)
	}

	return result, nil
}

// CreateRoleWithPermissions creates a new role with permissions
func (s *RoleService) CreateRoleWithPermissions(role *users.Role, permissionIDs []uuid.UUID) error {
	// Start a transaction
	tx := s.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create role
	if err := tx.Create(role).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("error creating role: %w", err)
	}

	// Add permissions
	for _, permID := range permissionIDs {
		rolePermission := users.RolePermission{
			RoleID:       role.ID,
			PermissionID: permID,
		}
		if err := tx.Create(&rolePermission).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("error assigning permission: %w", err)
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}

	return nil
}
