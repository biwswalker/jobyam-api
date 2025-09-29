package services

import (
	"job-connect-api/entity/other"
	"job-connect-api/models"

	"job-connect-api/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OtherService struct {
	DB *gorm.DB
}

// CreateOther service to create a new other record
func CreateOther(other other.Other) (other.Other, error) {
	return models.CreateOther(utils.DB, other)
}

// GetOthers service to retrieve all other records
func GetOthers() ([]other.Other, error) {
	return models.GetOthers(utils.DB)
}

// GetOtherByID service to retrieve an other record by ID
func GetOtherByID(id uuid.UUID) (other.Other, error) {
	return models.GetOtherByID(utils.DB, id)
}

// GetOtherByKey service to retrieve an other record by key
func GetOtherByKey(key string) (other.Other, error) {
	return models.GetOtherByKey(utils.DB, key)
}

// UpdateOther service to update an other record
func UpdateOther(other other.Other) (other.Other, error) {
	return models.UpdateOther(utils.DB, other)
}

// DeleteOther service to delete an other record
func DeleteOther(id uuid.UUID) error {
	return models.DeleteOther(utils.DB, id)
}
