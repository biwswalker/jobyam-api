package services

import (
	"job-connect-api/entity/jobs"
	"job-connect-api/utils"
	"log"
	"strings"

	"github.com/google/uuid"
)

// DeleteJob deletes a job by its ID
func DeleteJob(id uuid.UUID) error {
	// First check if job exists
	var job jobs.Job
	if err := utils.DB.First(&job, "id = ?", id).Error; err != nil {
		return err
	}

	// Delete the job
	return utils.DB.Delete(&job).Error
}

// DeleteCompany deletes a company by its ID
func DeleteCompany(id uuid.UUID) error {
	// First check if company exists
	var company jobs.Company
	if err := utils.DB.First(&company, "id = ?", id).Error; err != nil {
		return err
	}

	// Check if company has any associated jobs
	var count int64
	if err := utils.DB.Model(&jobs.Job{}).Where("company_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return utils.ErrForeignKeyViolation
	}

	// Delete the company
	return utils.DB.Delete(&company).Error
}

// DeleteJobType deletes a job type by its ID
func DeleteJobType(id uuid.UUID) error {
	// First check if job type exists
	var jobType jobs.JobType
	if err := utils.DB.First(&jobType, "id = ?", id).Error; err != nil {
		return err
	}

	// Check if job type has any associated jobs
	var count int64
	if err := utils.DB.Model(&jobs.Job{}).Where("job_type_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return utils.ErrForeignKeyViolation
	}

	// Delete the job type
	return utils.DB.Delete(&jobType).Error
}

// DeleteJobManpower deletes a job manpower record by ID and its associated file from S3
func DeleteJobManpower(id uuid.UUID) error {
	// First, retrieve the job manpower to get the certificate file URL
	var jobManpower jobs.JobManpower
	if err := utils.DB.First(&jobManpower, "id = ?", id).Error; err != nil {
		return utils.ErrRecordNotFound
	}

	// If there's a certificate file, delete it from S3
	if jobManpower.Certificate != "" {
		// Extract filename from the URL
		parts := strings.Split(jobManpower.Certificate, "/")
		fileName := ""
		if len(parts) > 0 {
			fileName = parts[len(parts)-1]
		}

		if fileName != "" {
			// Initialize S3 service
			s3Service := NewS3Service()

			// Delete the file from S3 - don't stop the deletion process if this fails
			if err := s3Service.DeleteFile(fileName, "certificates"); err != nil {
				// Log the error but continue with record deletion
				log.Printf("Warning: Failed to delete certificate file from S3: %v", err)
			}
		}
	}

	// Delete the job manpower record from the database
	if err := utils.DB.Delete(&jobManpower).Error; err != nil {
		return err
	}

	return nil
}
