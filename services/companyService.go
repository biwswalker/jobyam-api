package services

import (
	"github.com/google/uuid"
	"job-connect-api/entity/jobs"
	"job-connect-api/utils"
)

// GetAllCompanies retrieves all companies from the database, ordered by name in ascending order
func GetAllCompanies() ([]jobs.Company, error) {
	var companies []jobs.Company
	if err := utils.DB.Order("name ASC").Find(&companies).Error; err != nil {
		return nil, err
	}
	return companies, nil
}

// GetCompanyByID retrieves a company by its ID
func GetCompanyByID(id uuid.UUID) (*jobs.Company, error) {
	var company jobs.Company
	if err := utils.DB.First(&company, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &company, nil
}
