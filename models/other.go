package models

import (
	"errors"
	"job-connect-api/entity/other"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CreateOther creates a new other record
func CreateOther(db *gorm.DB, newOther other.Other) (other.Other, error) {
	newOther.ID = uuid.New()
	result := db.Create(&newOther)
	return newOther, result.Error
}

// GetOthers retrieves all other records
func GetOthers(db *gorm.DB) ([]other.Other, error) {
	var others []other.Other
	result := db.Find(&others)
	return others, result.Error
}

// GetOtherByID retrieves an other record by ID
func GetOtherByID(db *gorm.DB, id uuid.UUID) (other.Other, error) {
	var otherItem other.Other
	result := db.First(&otherItem, "id = ?", id)
	if result.Error != nil {
		return otherItem, errors.New("record not found")
	}
	return otherItem, nil
}

// GetOtherByKey retrieves an other record by key
func GetOtherByKey(db *gorm.DB, key string) (other.Other, error) {
	var otherItem other.Other
	result := db.First(&otherItem, "key = ?", key)
	if result.Error != nil {
		return otherItem, errors.New("record not found")
	}
	return otherItem, nil
}

// UpdateOther updates an other record
func UpdateOther(db *gorm.DB, updatedOther other.Other) (other.Other, error) {
	var existingOther other.Other
	result := db.First(&existingOther, "id = ?", updatedOther.ID)
	if result.Error != nil {
		return existingOther, errors.New("record not found")
	}

	result = db.Save(&updatedOther)
	return updatedOther, result.Error
}

// DeleteOther deletes an other record
func DeleteOther(db *gorm.DB, id uuid.UUID) error {
	var otherItem other.Other
	result := db.First(&otherItem, "id = ?", id)
	if result.Error != nil {
		return errors.New("record not found")
	}

	result = db.Delete(&otherItem)
	return result.Error
}
