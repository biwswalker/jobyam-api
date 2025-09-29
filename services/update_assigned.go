package services

import (
	"job-connect-api/entity/users"
	"job-connect-api/utils"

	"github.com/google/uuid"
)

// UpdateAssignedService updates the assigned field for a MapUserJob record
func UpdateAssignedService(id uuid.UUID, assigned string) error {
	var mapUserJob users.MapUserJob
	if err := utils.DB.First(&mapUserJob, "id = ?", id).Error; err != nil {
		return err
	}
	mapUserJob.Assigned = assigned
	return utils.DB.Model(&mapUserJob).Select("Assigned").Updates(mapUserJob).Error
}
