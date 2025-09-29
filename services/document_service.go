package services

import (
	"job-connect-api/entity/jobs"
	"job-connect-api/utils"
)

// CreateJobDocument creates a new job document
func CreateJobDocument(input jobs.JobDocumentRequest) (*jobs.JobDocument, error) {
	document := &jobs.JobDocument{
		Name:          input.Name,
		Description:   input.Description,
		SampleDoc:     input.SampleDoc,
		FormTemplates: input.FormTemplates,
		FileDownload:  input.FileDownload,
		Seq:           input.Seq,
	}

	// Start a transaction
	tx := utils.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Reset the sequence to the next available ID
	if err := tx.Exec("SELECT setval('job_document_id_seq', COALESCE((SELECT MAX(id) + 1 FROM job_document), 1), false)").Error; err != nil {
		tx.Rollback()
		utils.Logger.Error("Failed to reset sequence", "error", err)
		return nil, err
	}

	// Create the document
	if err := tx.Create(document).Error; err != nil {
		tx.Rollback()
		utils.Logger.Error("Failed to create job document", "error", err)
		return nil, err
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		utils.Logger.Error("Failed to commit transaction", "error", err)
		return nil, err
	}

	// Fetch the created document to ensure we have all fields populated
	var createdDoc jobs.JobDocument
	if err := utils.DB.First(&createdDoc, document.ID).Error; err != nil {
		utils.Logger.Error("Failed to fetch created document", "error", err)
		return nil, err
	}

	utils.Logger.Info("Successfully created job document", "id", createdDoc.ID)
	return &createdDoc, nil
}

// UpdateJobDocument updates an existing job document
func UpdateJobDocument(id int64, input jobs.JobDocumentRequest) (*jobs.JobDocument, error) {
	var document jobs.JobDocument
	if err := utils.DB.First(&document, id).Error; err != nil {
		return nil, utils.ErrRecordNotFound
	}

	// Update fields
	if input.Name != "" {
		document.Name = input.Name
	}
	if input.Description != "" {
		document.Description = input.Description
	}
	if input.SampleDoc != "" {
		document.SampleDoc = input.SampleDoc
	}
	if input.FormTemplates != "" {
		document.FormTemplates = input.FormTemplates
	}
	if input.FileDownload != "" {
		document.FileDownload = input.FileDownload
	}
	if input.Seq != nil {
		document.Seq = input.Seq
	}

	if err := utils.DB.Save(&document).Error; err != nil {
		return nil, err
	}

	return &document, nil
}

// DeleteJobDocument deletes a job document by ID
func DeleteJobDocument(id int64) error {
	var document jobs.JobDocument
	if err := utils.DB.First(&document, id).Error; err != nil {
		return utils.ErrRecordNotFound
	}

	s3Service := NewS3Service()
	err := s3Service.DeleteFile(document.FileDownload, "form")
	if err != nil {
		return err
	}

	if err := utils.DB.Delete(&document).Error; err != nil {
		return err
	}

	return nil
}
