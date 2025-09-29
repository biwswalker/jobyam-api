package controllers

import (
	"encoding/json"
	"job-connect-api/entity/jobs"
	"job-connect-api/models"
	"job-connect-api/services"
	"job-connect-api/utils"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetJobManpowers(c *gin.Context) {
	// Retrieve the JobManpower ID from the URL parameter
	idParam := c.Query("id")

	var jobManpowers []jobs.JobManpower

	if idParam != "" {
		// ดึงเฉพาะตัวที่มี ID ตรงกับที่ร้องขอ
		var jobManpower jobs.JobManpower
		if err := utils.DB.First(&jobManpower, "id = ?", idParam).Error; err != nil {
			utils.JSONResponse(c, http.StatusOK, gin.H{"error": "JobManpower record not found"})
			return
		}
		jobManpowers = append(jobManpowers, jobManpower)
	} else {
		// ดึงข้อมูลทั้งหมด
		if err := utils.DB.Order("name ASC").Find(&jobManpowers).Error; err != nil {
			utils.JSONResponse(c, http.StatusOK, gin.H{"error": "No JobManpower records found"})
			return
		}
	}

	// แปลงข้อมูลให้เป็นรูปแบบ response
	var details []models.JobManpowerDetail
	for _, jobManpower := range jobManpowers {
		details = append(details, models.JobManpowerDetail{
			ID:             jobManpower.ID,
			Name:           jobManpower.Name,
			Detail:         jobManpower.Detail,
			Contract:       jobManpower.Contract,
			ContractNumber: jobManpower.ContractNumber,
			Certificate:    jobManpower.Certificate,
			Address:        jobManpower.Address,
			Location:       jobManpower.Location,
			Status:         jobManpower.Status,
		})
	}

	utils.JSONResponse(c, http.StatusOK, details)
}

// CreateJobManpower adds a new JobManpower record to the database
func CreateJobManpower(c *gin.Context) {
	// Retrieve the JSON payload from the "data" form field
	dataJSON := c.PostForm("data")
	if dataJSON == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JobManpower data is missing"})
		return
	}

	var jobManpower jobs.JobManpower
	if err := json.Unmarshal([]byte(dataJSON), &jobManpower); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON payload"})
		return
	}

	// Set basic fields
	jobManpower.ID = uuid.New()
	jobManpower.Status = true
	jobManpower.CreatedAt = time.Now()
	jobManpower.CreatedBy = "admin"

	// Process certificate file upload (expecting a PDF file in form-data field "certificate")
	file, err := c.FormFile("certificate")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Certificate file is required"})
		return
	}

	// Validate the file extension is .pdf (case-insensitive)
	if filepath.Ext(file.Filename) != ".pdf" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Certificate must be a PDF file"})
		return
	}

	// เปิดไฟล์ที่อัพโหลด
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open uploaded file: " + err.Error()})
		return
	}
	defer src.Close()

	// สร้างชื่อไฟล์ใหม่โดยใช้ UUID
	fileID := uuid.New()
	newFileName := fileID.String() + filepath.Ext(file.Filename)

	// อัพโหลดไฟล์ไปยัง S3
	s3Service := services.NewS3Service()
	fileURL, err := s3Service.UploadFile(src, newFileName, "certificates")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload certificate to S3: " + err.Error()})
		return
	}

	// Update the certificate field in jobManpower with the file URL
	jobManpower.Certificate = fileURL

	// Save jobManpower record in the database
	if err := utils.DB.Create(&jobManpower).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create job manpower record"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, jobManpower)
}

// SelectManpower returns all manpower records with id and name
func SelectManpower(c *gin.Context) {
	var manpowers []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	rows, err := utils.DB.Order("name ASC").Where("status = ?", true).Table("job_manpowers").Select("id, name").Rows()
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to fetch manpower"})
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			continue
		}
		manpowers = append(manpowers, struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}{ID: id, Name: name})
	}
	utils.JSONResponse(c, http.StatusOK, manpowers)
}

func UpdateJobManpowerCertificate(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid JobManpower ID"})
		return
	}

	var jobManpower jobs.JobManpower
	if err := utils.DB.First(&jobManpower, "id = ?", id).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "JobManpower not found"})
		return
	}

	formImgCertificate, err := c.MultipartForm()
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	filesImgCertificate := formImgCertificate.File["Certificate"]
	if len(filesImgCertificate) > 0 {
		// ใช้ไฟล์แรกในกรณีที่มีหลายไฟล์
		file := filesImgCertificate[0]

		// เปิดไฟล์ที่อัพโหลด
		src, err := file.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open certificate file: " + err.Error()})
			return
		}
		defer src.Close()

		// สร้างชื่อไฟล์ใหม่โดยใช้ UUID
		fileID := uuid.New()
		fileName := fileID.String() + filepath.Ext(file.Filename)

		// อัพโหลดไฟล์ไปยัง S3
		s3Service := services.NewS3Service()
		fileURL, err := s3Service.UploadFile(src, fileName, "certificates")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload certificate to S3: " + err.Error()})
			return
		}

		// ถ้ามีไฟล์เก่า ให้ลบออกจาก S3
		if jobManpower.Certificate != "" {
			// แยกชื่อไฟล์จาก URL
			parts := strings.Split(jobManpower.Certificate, "/")
			oldFileName := ""
			if len(parts) > 0 {
				oldFileName = parts[len(parts)-1]
			}

			// ลบไฟล์เก่า (ไม่จำเป็นต้องรอให้ลบเสร็จ)
			if oldFileName != "" {
				go func() {
					if err := s3Service.DeleteFile(oldFileName, "certificates"); err != nil {
						log.Printf("Failed to delete old certificate from S3: %v", err)
					}
				}()
			}
		}

		// อัปเดตฟิลด์ Certificate ใน JobManpower
		jobManpower.Certificate = fileURL
		jobManpower.UpdatedAt = time.Now()

		// บันทึกข้อมูลที่อัปเดตลงในฐานข้อมูล
		if err := utils.DB.Save(&jobManpower).Error; err != nil {
			utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update JobManpower Certificate"})
			return
		}
	}

	utils.JSONResponse(c, http.StatusOK, jobManpower)

}

// UpdateJobManpower updates an existing JobManpower record
func UpdateJobManpower(c *gin.Context) {
	// Get the ID from the URL parameter
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid JobManpower ID"})
		return
	}

	// Find existing record
	var existingJobManpower jobs.JobManpower
	if err := utils.DB.First(&existingJobManpower, "id = ?", id).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "JobManpower not found"})
		return
	}

	// Parse updated data from JSON body
	var updatedData jobs.JobManpower
	if err := c.ShouldBindJSON(&updatedData); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	// Update fields
	existingJobManpower.Name = updatedData.Name
	existingJobManpower.Detail = updatedData.Detail
	existingJobManpower.Contract = updatedData.Contract
	existingJobManpower.ContractNumber = updatedData.ContractNumber
	existingJobManpower.Address = updatedData.Address
	existingJobManpower.Location = updatedData.Location
	existingJobManpower.Status = updatedData.Status
	existingJobManpower.UpdatedAt = time.Now()

	// Process certificate file if uploaded
	file, err := c.FormFile("certificate")
	if err == nil {
		// Validate file extension
		if filepath.Ext(file.Filename) != ".pdf" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Certificate must be a PDF file"})
			return
		}

		// Open uploaded file
		src, err := file.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open uploaded file: " + err.Error()})
			return
		}
		defer src.Close()

		// Create a new filename with UUID
		fileID := uuid.New()
		newFileName := fileID.String() + filepath.Ext(file.Filename)

		// Upload file to S3
		s3Service := services.NewS3Service()
		fileURL, err := s3Service.UploadFile(src, newFileName, "certificates")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload certificate to S3: " + err.Error()})
			return
		}

		// Delete old certificate file if exists
		if existingJobManpower.Certificate != "" {
			parts := strings.Split(existingJobManpower.Certificate, "/")
			oldFileName := ""
			if len(parts) > 0 {
				oldFileName = parts[len(parts)-1]
			}

			if oldFileName != "" {
				go func() {
					if err := s3Service.DeleteFile(oldFileName, "certificates"); err != nil {
						log.Printf("Failed to delete old certificate from S3: %v", err)
					}
				}()
			}
		}

		// Update certificate URL
		existingJobManpower.Certificate = fileURL
	}

	// Save updated record to database
	if err := utils.DB.Save(&existingJobManpower).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update job manpower record"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, existingJobManpower)
}

// GetJobManpowerByID retrieves a specific JobManpower record by ID
func GetJobManpowerByID(c *gin.Context) {
	// Get ID from URL parameter
	idParam := c.Param("id")

	// Validate UUID format
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid JobManpower ID format"})
		return
	}

	// Find the JobManpower record
	var jobManpower jobs.JobManpower
	if err := utils.DB.First(&jobManpower, "id = ?", id).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "JobManpower record not found"})
		return
	}

	// Convert to response format
	detail := models.JobManpowerDetail{
		ID:             jobManpower.ID,
		Name:           jobManpower.Name,
		Detail:         jobManpower.Detail,
		Contract:       jobManpower.Contract,
		ContractNumber: jobManpower.ContractNumber,
		Certificate:    jobManpower.Certificate,
		Address:        jobManpower.Address,
		Location:       jobManpower.Location,
		Status:         jobManpower.Status,
	}

	utils.JSONResponse(c, http.StatusOK, detail)
}
