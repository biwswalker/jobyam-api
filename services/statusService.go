package services

import (
	"github.com/google/uuid"
	"job-connect-api/entity/jobs"
	"job-connect-api/entity/users"
	"job-connect-api/utils"
	"time"
)

// UpdateJobTypeStatus updates the status of a JobType
func UpdateJobTypeStatus(id uuid.UUID, status bool, updatedBy string) error {
	result := utils.DB.Model(&jobs.JobType{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
			"updated_by": updatedBy,
		})
	return result.Error
}

// UpdateActivityJobStatus updates the status of an ActivityJob
func UpdateActivityJobStatus(id uuid.UUID, status bool, updatedBy string) error {
	result := utils.DB.Model(&jobs.ActivityJob{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
			"updated_by": updatedBy,
		})
	return result.Error
}

// UpdateTemplateMasterStatus updates the status of a TemplateMaster
func UpdateTemplateMasterStatus(id uuid.UUID, status bool, updatedBy string) error {
	result := utils.DB.Model(&jobs.TemplateMaster{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
			"updated_by": updatedBy,
		})
	return result.Error
}

// UpdatePlanMasterStatus updates the status of a PlanMaster
func UpdatePlanMasterStatus(id uuid.UUID, status bool, updatedBy string) error {
	result := utils.DB.Model(&jobs.PlanMaster{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
			"updated_by": updatedBy,
		})
	return result.Error
}

// UpdateJobManpowerStatus updates the status of a JobManpower
func UpdateJobManpowerStatus(id uuid.UUID, status bool, updatedBy string) error {
	result := utils.DB.Model(&jobs.JobManpower{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
			"updated_by": updatedBy,
		})
	return result.Error
}

// UpdateUserStatus updates the status of a User
func UpdateUserStatus(id uuid.UUID, status bool, updatedBy string) error {
	result := utils.DB.Model(&users.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
			"updated_by": updatedBy,
		})
	return result.Error
}

// UpdateRoleStatus updates the status of a Role
func UpdateRoleStatus(id uuid.UUID, status bool, updatedBy string) error {
	result := utils.DB.Model(&users.Role{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
			"updated_by": updatedBy,
		})
	return result.Error
}

// UpdateMapUserJobStatus updates the status of a MapUserJob
func UpdateMapUserJobStatus(id uuid.UUID, status bool, updatedBy string) error {
	result := utils.DB.Model(&users.MapUserJob{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
			"updated_by": updatedBy,
		})
	return result.Error
}
