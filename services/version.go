package services

import (
	"job-connect-api/models"
	"job-connect-api/utils"
)

func GetVersion() (*models.Version, error) {
	var version models.Version
	err := utils.DB.Table("version").Limit(1).Find(&version).Error
	if err != nil {
		return nil, err
	}
	return &version, nil
}
