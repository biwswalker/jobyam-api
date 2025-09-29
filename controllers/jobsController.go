package controllers

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"job-connect-api/entity/jobs"
	"job-connect-api/entity/logs"
	"job-connect-api/models"
	"job-connect-api/services"
	"job-connect-api/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func SearchJobs(c *gin.Context) {
	id := c.Query("user_id")
	query := c.Query("query")
	typeParam := c.Query("type")
	userId := c.Query("userId")
	jobManpowerId := c.Query("jobManpowerId")
	companyId := c.Query("companyId")
	role := c.Query("role")
	search := c.Query("search")

	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	// Ensure valid pagination values
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 10000 {
		limit = 10
	}

	logStr := utils.BuildLogJSONAny(map[string]interface{}{
		"query":         query,
		"type":          typeParam,
		"userId":        userId,
		"jobManpowerId": jobManpowerId,
		"companyId":     companyId,
		"role":          role,
	})

	if id != "" {
		services.CreateLog(&logs.AdminLogs{
			Username:     id,
			ActionType:   utils.ActionJobPosting,
			ActionDetail: logStr,
			IPAddress:    c.ClientIP(),
			Device:       c.Request.UserAgent(),
			Status:       utils.LogStatusSuccess,
			CreatedAt:    time.Now(),
		})
	}

	jobsData, total, err := services.SearchJobsService(search, query, typeParam, userId, jobManpowerId, companyId, role, page, limit)
	if err != nil {
		if err.Error() == "Query parameter is required" {
			services.CreateLog(&logs.AdminLogs{
				Username:     id,
				ActionType:   utils.ActionJobPosting,
				ActionDetail: logStr,
				IPAddress:    c.ClientIP(),
				Device:       c.Request.UserAgent(),
				Status:       utils.LogStatusFailed,
				CreatedAt:    time.Now(),
			})
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			services.CreateLog(&logs.AdminLogs{
				Username:     id,
				ActionType:   utils.ActionJobPosting,
				ActionDetail: logStr,
				IPAddress:    c.ClientIP(),
				Device:       c.Request.UserAgent(),
				Status:       utils.LogStatusFailed,
				CreatedAt:    time.Now(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search jobs"})
		}
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:     id,
		ActionType:   utils.ActionJobPosting,
		ActionDetail: logStr,
		IPAddress:    c.ClientIP(),
		Device:       c.Request.UserAgent(),
		Status:       utils.LogStatusSuccess,
		CreatedAt:    time.Now(),
	})
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	response := gin.H{
		"data": jobsData,
		"pagination": gin.H{
			"current_page": page,
			"total_pages":  totalPages,
			"total_items":  total,
			"per_page":     limit,
			"has_next":     page < totalPages,
			"has_previous": page > 1,
		},
	}
	utils.JSONResponse(c, http.StatusOK, response)
}

func CreateJob(c *gin.Context) {
	var job jobs.Job
	jobData := c.PostForm("job")
	print(jobData)
	if jobData == "" {
		services.CreateLog(&logs.AdminLogs{
			Username:   job.CreatedBy,
			ActionType: utils.ActionCreateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": job,
				"error":   "Job data is missing",
				"message": "Job data is missing",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Job data is missing"})
		return
	}

	if err := json.Unmarshal([]byte(jobData), &job); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   job.CreatedBy,
			ActionType: utils.ActionCreateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": job,
				"error":   err.Error(),
				"message": "Failed to parse form data",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON payload"})
		return
	}

	job.ID = uuid.New()
	job.Status = false
	job.CreatedAt = time.Now()
	// job.CreatedBy = job.CreatedBy

	s3Service := services.NewS3Service()

	formImgTitleMedia, err := c.MultipartForm()
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   job.CreatedBy,
			ActionType: utils.ActionCreateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": job,
				"error":   err.Error(),
				"message": "Failed to parse form data",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	filesImgTitleMedia := formImgTitleMedia.File["titleMedia"]
	if len(filesImgTitleMedia) > 0 {
		file := filesImgTitleMedia[0]

		src, err := file.Open()
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   job.CreatedBy,
				ActionType: utils.ActionCreateJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": job,
					"error":   err.Error(),
					"message": "Failed to open uploaded file",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open uploaded file"})
			return
		}
		defer src.Close()

		fileID := uuid.New()
		fileName := fileID.String() + filepath.Ext(file.Filename)

		fileURL, err := s3Service.UploadFile(src, fileName, "title_media")
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   job.CreatedBy,
				ActionType: utils.ActionCreateJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": job,
					"error":   err.Error(),
					"message": "Failed to upload title media to S3",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload title media to S3: " + err.Error()})
			return
		}

		job.TitleMedia = fileURL
	}

	if err := utils.DB.Omit("Images", "Videos", "Company", "JobType").Create(&job).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   job.CreatedBy,
			ActionType: utils.ActionCreateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": job,
				"error":   err.Error(),
				"message": "Failed to create job",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	formImg, err := c.MultipartForm()
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   job.CreatedBy,
			ActionType: utils.ActionCreateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": job,
				"error":   err.Error(),
				"message": "Failed to parse form data",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	filesImg := formImg.File["images"]

	for _, file := range filesImg {
		src, err := file.Open()
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   job.CreatedBy,
				ActionType: utils.ActionCreateJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": job,
					"error":   err.Error(),
					"message": "Failed to open image file",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open image file"})
			return
		}
		defer src.Close()

		imageID := uuid.New()
		fileName := imageID.String() + filepath.Ext(file.Filename)

		fileURL, err := s3Service.UploadFile(src, fileName, "images")
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   job.CreatedBy,
				ActionType: utils.ActionCreateJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": job,
					"error":   err.Error(),
					"message": "Failed to upload image to S3",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload image to S3: " + err.Error()})
			return
		}

		image := jobs.Image{
			ID:       imageID,
			JobID:    job.ID,
			ImageURL: fileURL,
		}

		// Save the image record in the database
		if err := utils.DB.Create(&image).Error; err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   job.CreatedBy,
				ActionType: utils.ActionCreateJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": job,
					"error":   err.Error(),
					"message": "Failed to create job image record",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create job image record"})
			return
		}
	}

	form, err := c.MultipartForm()
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   job.CreatedBy,
			ActionType: utils.ActionCreateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": job,
				"error":   err.Error(),
				"message": "Failed to parse form data",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	files := form.File["videos"]

	for _, file := range files {
		src, err := file.Open()
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   job.CreatedBy,
				ActionType: utils.ActionCreateJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": job,
					"error":   err.Error(),
					"message": "Failed to open video file",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open video file"})
			return
		}
		defer src.Close()

		videoID := uuid.New()
		fileName := videoID.String() + filepath.Ext(file.Filename)

		fileURL, err := s3Service.UploadFile(src, fileName, "videos")
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   job.CreatedBy,
				ActionType: utils.ActionCreateJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": job,
					"error":   err.Error(),
					"message": "Failed to upload video to S3",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload video to S3: " + err.Error()})
			return
		}

		video := jobs.Video{
			ID:        videoID,
			JobID:     job.ID,
			VideoURL:  fileURL,
			CreatedAt: time.Now(),
			CreatedBy: job.CreatedBy,
		}

		if err := utils.DB.Create(&video).Error; err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   job.CreatedBy,
				ActionType: utils.ActionCreateJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": jobData,
					"error":   err.Error(),
					"message": "Failed to create job video record",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create job video record"})
			return
		}
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   job.CreatedBy,
		ActionType: utils.ActionCreateJob,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  jobData,
			"response": job,
			"message":  "Job created successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})
	utils.JSONResponse(c, http.StatusCreated, job)
}

// DeleteJobImage deletes a job image by its ID
func DeleteJobImage(c *gin.Context) {
	// รับ ID ของ image จาก URL
	id := c.Param("id")

	// ตรวจสอบว่า image มีอยู่ในฐานข้อมูลหรือไม่
	var image jobs.Image
	if err := utils.DB.First(&image, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Image not found"})
		return
	}

	// ลบไฟล์ภาพออกจาก S3
	s3Service := services.NewS3Service()

	// แยกชื่อไฟล์จาก URL
	parts := strings.Split(image.ImageURL, "/")
	fileName := ""
	if len(parts) > 0 {
		fileName = parts[len(parts)-1]
	}

	if err := s3Service.DeleteFile(fileName, "images"); err != nil {
		fmt.Printf("Warning: failed to delete image from S3: %v\n", err)
		// Continue with deletion from database even if S3 deletion fails
	}

	// ลบข้อมูล image ออกจากฐานข้อมูล
	if err := utils.DB.Delete(&image).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete image record"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Image deleted successfully"})
}

func CreateJobImage(c *gin.Context) {
	jobID := c.Param("jobID")
	var job jobs.Job
	if err := utils.DB.First(&job, "id = ?", jobID).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	formImg, err := c.MultipartForm()
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	filesImg := formImg.File["images"]
	if len(filesImg) == 0 {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "No images provided"})
		return
	}

	s3Service := services.NewS3Service()

	var createdImages []jobs.Image

	for _, file := range filesImg {
		src, err := file.Open()
		if err != nil {
			utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to open image file"})
			return
		}
		defer src.Close()

		imageID := uuid.New()
		fileName := imageID.String() + filepath.Ext(file.Filename)

		fileURL, err := s3Service.UploadFile(src, fileName, "images")
		if err != nil {
			utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to upload image to S3: " + err.Error()})
			return
		}

		image := jobs.Image{
			ID:       imageID,
			JobID:    job.ID,
			ImageURL: fileURL,
		}

		if err := utils.DB.Create(&image).Error; err != nil {
			utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to create job image"})
			return
		}

		createdImages = append(createdImages, image)
	}

	utils.JSONResponse(c, http.StatusCreated, createdImages)
}

// CreateJobVideo adds a new video to a job
func CreateJobVideo(c *gin.Context) {
	// รับ ID ของ job จาก URL
	jobID := c.Param("jobID")

	// ตรวจสอบว่า job มีอยู่ในฐานข้อมูลหรือไม่
	var job jobs.Job
	if err := utils.DB.First(&job, "id = ?", jobID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	// รับไฟล์วิดีโอจาก form-data
	formVideo, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	filesVideo := formVideo.File["videos"]
	if len(filesVideo) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No videos provided"})
		return
	}

	// Initialize S3 service
	s3Service := services.NewS3Service()

	// บันทึกไฟล์วิดีโอแต่ละไฟล์
	var createdVideos []jobs.Video
	for _, file := range filesVideo {
		// เปิดไฟล์
		src, err := file.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open video file"})
			return
		}
		defer src.Close()

		videoID := uuid.New()
		fileName := videoID.String() + filepath.Ext(file.Filename)

		// อัพโหลดไฟล์ไปยัง S3
		fileURL, err := s3Service.UploadFile(src, fileName, "videos")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload video to S3: " + err.Error()})
			return
		}

		// สร้างเรคคอร์ดในโมเดล Video
		video := jobs.Video{
			ID:        videoID,
			JobID:     job.ID,
			VideoURL:  fileURL,
			CreatedAt: time.Now(),
			CreatedBy: "admin",
		}

		// บันทึกข้อมูล video ลงในฐานข้อมูล
		if err := utils.DB.Create(&video).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create job video"})
			return
		}

		createdVideos = append(createdVideos, video)
	}

	utils.JSONResponse(c, http.StatusCreated, createdVideos)
}

// DeleteJobVideo deletes a job video by its ID
func DeleteJobVideo(c *gin.Context) {
	// รับ ID ของ video จาก URL
	id := c.Param("id")

	// ตรวจสอบว่า video มีอยู่ในฐานข้อมูลหรือไม่
	var video jobs.Video
	if err := utils.DB.First(&video, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	// ลบไฟล์วิดีโอออกจาก S3
	s3Service := services.NewS3Service()

	// แยกชื่อไฟล์จาก URL
	parts := strings.Split(video.VideoURL, "/")
	fileName := ""
	if len(parts) > 0 {
		fileName = parts[len(parts)-1]
	}

	if err := s3Service.DeleteFile(fileName, "videos"); err != nil {
		fmt.Printf("Warning: failed to delete video from S3: %v\n", err)
		// Continue with deletion from database even if S3 deletion fails
	}

	// ลบข้อมูล video ออกจากฐานข้อมูล
	if err := utils.DB.Delete(&video).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete video record"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Video deleted successfully"})
}

func UpdateJob(c *gin.Context) {
	id := c.Param("id")

	var updatedJob jobs.Job
	jobData := c.PostForm("job")

	var existingJob jobs.Job
	if err := utils.DB.First(&existingJob, "id = ?", id).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   updatedJob.CreatedBy,
			ActionType: utils.ActionUpdateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": id,
				"error":   err.Error(),
				"message": "Job not found",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	if jobData == "" {
		services.CreateLog(&logs.AdminLogs{
			Username:   updatedJob.CreatedBy,
			ActionType: utils.ActionUpdateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": id,
				"error":   "Job data is missing",
				"message": "Job data is missing",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Job data is missing"})
		return
	}

	if err := json.Unmarshal([]byte(jobData), &updatedJob); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   updatedJob.CreatedBy,
			ActionType: utils.ActionUpdateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": id,
				"error":   err.Error(),
				"message": "Invalid JSON payload",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON payload"})
		return
	}

	existingJob.Title = updatedJob.Title
	// Remove S3 base URL from TitleMedia if it exists
	titleMedia := strings.Replace(updatedJob.TitleMedia, os.Getenv("AWS_S3_ENDPOINT"), "", 1)
	existingJob.TitleMedia = titleMedia
	existingJob.JobOwner = updatedJob.JobOwner
	existingJob.Score = updatedJob.Score
	existingJob.SalaryStart = updatedJob.SalaryStart
	existingJob.SalaryEnd = updatedJob.SalaryEnd
	existingJob.StartDate = updatedJob.StartDate
	existingJob.EndDate = updatedJob.EndDate
	existingJob.TimeStart = updatedJob.TimeStart
	existingJob.TimeEnd = updatedJob.TimeEnd
	existingJob.Description = updatedJob.Description
	existingJob.Qualifications = updatedJob.Qualifications
	existingJob.Address = updatedJob.Address
	existingJob.Location = updatedJob.Location
	existingJob.Status = updatedJob.Status
	existingJob.CandidateCriteria = updatedJob.CandidateCriteria
	existingJob.CompanyID = updatedJob.CompanyID
	existingJob.JobTypeID = updatedJob.JobTypeID
	existingJob.UpdatedAt = time.Now()
	existingJob.AcceptingPosition = updatedJob.AcceptingPosition
	existingJob.WorkingHoursPerWeek = updatedJob.WorkingHoursPerWeek
	existingJob.UpdatedBy = updatedJob.CreatedBy

	if err := utils.DB.Save(&existingJob).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   updatedJob.CreatedBy,
			ActionType: utils.ActionUpdateJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": id,
				"error":   err.Error(),
				"message": "Failed to update job",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update job"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   updatedJob.CreatedBy,
		ActionType: utils.ActionUpdateJob,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": id,
			"message": "Job updated successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})
	utils.JSONResponse(c, http.StatusOK, existingJob)
}

// UpdateJobStatus updates the status of a job by its ID
func UpdateJobStatus(c *gin.Context) {
	// รับ ID ของ job จาก URL
	id := c.Param("id")

	// รับข้อมูล status จาก request body
	var requestBody struct {
		Status bool `json:"status"`
	}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// ตรวจสอบว่า job มีอยู่ในฐานข้อมูลหรือไม่
	var job jobs.Job
	if err := utils.DB.First(&job, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	// อัปเดตฟิลด์ Status
	job.Status = requestBody.Status
	job.UpdatedAt = time.Now()
	job.UpdatedBy = "admin"

	// บันทึกข้อมูลที่อัปเดตลงในฐานข้อมูล
	if err := utils.DB.Save(&job).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update job status"})
		return
	}

	// c.JSON(http.StatusOK, gin.H{"data": job})
	utils.JSONResponse(c, http.StatusOK, job)
}

func UpdateJobTypes(c *gin.Context) {
	// Get job type ID from URL parameter
	idParam := c.Param("id")
	if idParam == "" {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Job type ID is required"})
		return
	}

	// Parse UUID
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid job type ID format"})
		return
	}

	// Get job type data from request body
	var jobType models.JobType
	if err := c.ShouldBindJSON(&jobType); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Update job type in database
	if err := utils.DB.Model(&models.JobType{}).Where("id = ?", id).Updates(jobType).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update job type"})
		return
	}

	// Get updated job type
	var updatedJobType models.JobType
	if err := utils.DB.First(&updatedJobType, id).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to fetch updated job type"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, updatedJobType)
}

func UpdateCompany(c *gin.Context) {
	// Get the company ID from URL parameter
	idParam := c.Param("id")
	if idParam == "" {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Company ID is required"})
		return
	}

	// Parse the UUID
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid company ID format"})
		return
	}

	// Parse the request body
	var updateData struct {
		Name      string `json:"name"`
		Address   string `json:"address"`
		Email     string `json:"email"`
		Status    bool   `json:"status"`
		UpdatedBy string `json:"updatedBy"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request body"})
		return
	}

	// Find the company
	var company jobs.Company
	if err := utils.DB.First(&company, id).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, []string{"Company not found"})
		return
	}

	// Update the company fields
	if updateData.Name != "" {
		company.Name = updateData.Name
	}
	if updateData.Address != "" {
		company.Address = updateData.Address
	}
	if updateData.Email != "" {
		company.Email = updateData.Email
	}
	company.Status = updateData.Status
	company.UpdatedBy = updateData.UpdatedBy
	company.UpdatedAt = time.Now()

	// Save the changes
	if err := utils.DB.Save(&company).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update company"})
		return
	}

	// Return the updated company
	utils.JSONResponse(c, http.StatusOK, company)
}

func GetJobsType(c *gin.Context) {
	// Get query parameters
	idParam := c.Query("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")
	sortBy := c.DefaultQuery("sortBy", "name")      // Default sort by name
	sortOrder := c.DefaultQuery("sortOrder", "asc") // Default sort order

	// Ensure page and limit are valid
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 10000 {
		limit = 10
	}
	offset := (page - 1) * limit

	// For single record by ID
	if idParam != "" {
		var jobType jobs.JobType
		if err := utils.DB.First(&jobType, "id = ?", idParam).Error; err != nil {
			utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "Job type not found"})
			return
		}
		utils.JSONResponse(c, http.StatusOK, gin.H{
			"data": models.JobType{
				ID:      jobType.ID,
				Name:    jobType.Name,
				SubName: jobType.SubName,
				Status:  jobType.Status,
			},
		})
		return
	}

	// Build query for paginated results
	db := utils.DB.Model(&jobs.JobType{})

	// Apply search filter if provided
	if search != "" {
		searchPattern := "%" + search + "%"
		db = db.Where("name ILIKE ? OR sub_name ILIKE ?", searchPattern, searchPattern)
	}

	// Apply sorting
	allowedSortFields := map[string]bool{
		"name":      true,
		"sub_name":  true,
		"status":    true,
		"createdAt": true,
		"updatedAt": true,
	}

	// Validate sort order
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "asc" // Default to asc if invalid
	}

	// Validate and apply sort field
	if _, exists := allowedSortFields[sortBy]; exists {
		db = db.Order(fmt.Sprintf("%s %s", sortBy, sortOrder))
	} else {
		db = db.Order("name ASC") // Default sorting if invalid field
	}

	// Count total records for pagination
	var total int64
	countQuery := db // Create a separate query for counting
	if err := countQuery.Count(&total).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to count job types"})
		return
	}

	// Get paginated results
	var jobTypes []jobs.JobType
	if err := db.Order("name ASC").
		Offset(offset).
		Limit(limit).
		Find(&jobTypes).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to fetch job types"})
		return
	}

	// Convert to response model
	var details []models.JobType
	for _, jobType := range jobTypes {
		details = append(details, models.JobType{
			ID:      jobType.ID,
			Name:    jobType.Name,
			SubName: jobType.SubName,
			Status:  jobType.Status,
		})
	}

	// Prepare pagination response
	response := gin.H{
		"data": details,
		"pagination": gin.H{
			"total":     total,
			"page":      page,
			"limit":     limit,
			"totalPage": int(math.Ceil(float64(total) / float64(limit))),
		},
	}

	utils.JSONResponse(c, http.StatusOK, response)
}

func SelectJobsType(c *gin.Context) {
	type JobTypeSelect struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}

	var jobTypes []JobTypeSelect
	if err := utils.DB.Model(&jobs.JobType{}).
		Select("id, name").
		Where("status = ?", true).
		Order("name ASC").
		Find(&jobTypes).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to fetch job types"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, jobTypes)
}

func CreateJobsType(c *gin.Context) {
	var jobType jobs.JobType
	if err := c.ShouldBindJSON(&jobType); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Generate a new UUID for the job type
	jobType.ID = uuid.New()
	jobType.Status = true
	// Start a transaction
	tx := utils.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create the job type
	if err := tx.Create(&jobType).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create job type"})
		return
	}

	// Get all template masters
	var templateMasters []jobs.TemplateMaster
	if err := tx.Find(&templateMasters).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch template masters"})
		return
	}

	// Update job_type array in all template masters
	for _, tm := range templateMasters {
		// Check if job type ID already exists in the array
		jobTypeIDStr := jobType.ID.String()
		exists := false
		for _, jt := range tm.JobType {
			if jt == jobTypeIDStr {
				exists = true
				break
			}
		}

		// If not exists, append to the array
		if !exists {
			updatedJobTypes := append(tm.JobType, jobTypeIDStr)
			if err := tx.Model(&jobs.TemplateMaster{}).
				Where("id = ?", tm.ID).
				Update("job_type", updatedJobTypes).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update template master"})
				return
			}
		}
	}

	// If no template masters exist, create a default one
	if len(templateMasters) == 0 {
		templateMaster := jobs.TemplateMaster{
			ID:      uuid.New(),
			JobType: pq.StringArray{jobType.ID.String()},
			Status:  true,
		}
		if err := tx.Create(&templateMaster).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create default template master"})
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction failed"})
		return
	}

	utils.JSONResponse(c, http.StatusCreated, jobType)
}

func UpdateJobTypeStatus(c *gin.Context) {
	// รับ ID ของ JobType จาก URL
	id := c.Param("id")

	// รับข้อมูล Status จาก request body
	var requestBody struct {
		Status bool `json:"status"`
	}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// ตรวจสอบว่า JobType มีอยู่ในฐานข้อมูลหรือไม่
	var jobType jobs.JobType
	if err := utils.DB.First(&jobType, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "JobType not found"})
		return
	}

	// อัปเดตฟิลด์ Status
	jobType.Status = requestBody.Status
	jobType.UpdatedAt = time.Now()

	// บันทึกข้อมูลที่อัปเดตลงในฐานข้อมูล
	if err := utils.DB.Save(&jobType).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update JobType status"})
		return
	}

	// ตอบกลับด้วยข้อมูลที่อัปเดตแล้ว
	// c.JSON(http.StatusOK, gin.H{
	// 	"message": "JobType status updated successfully",
	// 	"data":    jobType,
	// })
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "JobType status updated successfully",
		"data":    jobType,
	})
}

func UpdateCompanyStatus(c *gin.Context) {
	// รับ ID ของ Company จาก URL
	id := c.Param("id")

	// รับข้อมูล Status จาก request body
	var requestBody struct {
		Status bool `json:"status"`
	}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// ตรวจสอบว่า Company มีอยู่ในฐานข้อมูลหรือไม่
	var company jobs.Company
	if err := utils.DB.First(&company, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		return
	}

	// อัปเดตฟิลด์ Status
	company.Status = requestBody.Status
	company.UpdatedAt = time.Now()

	// บันทึกข้อมูลที่อัปเดตลงในฐานข้อมูล
	if err := utils.DB.Save(&company).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update Company status"})
		return
	}

	// ตอบกลับด้วยข้อมูลที่อัปเดตแล้ว
	// c.JSON(http.StatusOK, gin.H{
	// 	"message": "Company status updated successfully",
	// 	"data":    company,
	// })
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Company status updated successfully",
		"data":    company,
	})
}

func UpdateActivityJobStatus(c *gin.Context) {
	// รับ ID ของ ActivityJob จาก URL
	id := c.Param("id")

	// รับข้อมูล Status จาก request body
	var requestBody struct {
		Status bool `json:"status"`
	}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// ตรวจสอบว่า ActivityJob มีอยู่ในฐานข้อมูลหรือไม่
	var activityJob jobs.ActivityJob
	if err := utils.DB.First(&activityJob, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ActivityJob not found"})
		return
	}

	// อัปเดตฟิลด์ Status
	activityJob.Status = requestBody.Status
	activityJob.UpdatedAt = time.Now()

	// บันทึกข้อมูลที่อัปเดตลงในฐานข้อมูล
	if err := utils.DB.Save(&activityJob).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update ActivityJob status"})
		return
	}

	// ตอบกลับด้วยข้อมูลที่อัปเดตแล้ว
	// c.JSON(http.StatusOK, gin.H{
	// 	"message": "ActivityJob status updated successfully",
	// 	"data":    activityJob,
	// })
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "ActivityJob status updated successfully",
		"data":    activityJob,
	})
}

func UpdateTemplateMasterStatus(c *gin.Context) {
	// รับ ID ของ TemplateMaster จาก URL
	id := c.Param("id")

	// รับข้อมูล Status จาก request body
	var requestBody struct {
		Status bool `json:"status"`
	}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// ตรวจสอบว่า TemplateMaster มีอยู่ในฐานข้อมูลหรือไม่
	var templateMaster jobs.TemplateMaster
	if err := utils.DB.First(&templateMaster, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "TemplateMaster not found"})
		return
	}

	// อัปเดตฟิลด์ Status
	templateMaster.Status = requestBody.Status
	templateMaster.UpdatedAt = time.Now()

	// บันทึกข้อมูลที่อัปเดตลงในฐานข้อมูล
	if err := utils.DB.Save(&templateMaster).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update TemplateMaster status"})
		return
	}

	// ตอบกลับด้วยข้อมูลที่อัปเดตแล้ว
	// c.JSON(http.StatusOK, gin.H{
	// 	"message": "TemplateMaster status updated successfully",
	// 	"data":    templateMaster,
	// })
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "TemplateMaster status updated successfully",
		"data":    templateMaster,
	})
}

func CreateCompany(c *gin.Context) {
	var company jobs.Company
	if err := c.ShouldBindJSON(&company); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Generate a new UUID for the company
	company.ID = uuid.New()
	company.Status = true
	company.CreatedAt = time.Now()
	company.UpdatedAt = time.Now()
	if err := utils.DB.Create(&company).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create company"})
		return
	}
	// c.JSON(http.StatusCreated, company)
	utils.JSONResponse(c, http.StatusCreated, company)
}

func GetScore(c *gin.Context) {
	// New logic: Get max score for each range
	var maxScores []struct {
		RangeLabel string
		MaxScore   float64
	}

	rows, err := utils.DB.Raw(`
		SELECT 
			CASE 
				WHEN j.score::NUMERIC BETWEEN 10.00 AND 19.99 THEN 'slide'
				ELSE 'notslide'
			END AS range_label,
			MAX(j.score::NUMERIC) AS max_score
		FROM jobs j
		WHERE j.score::NUMERIC BETWEEN 10.00 AND 99.99
		GROUP BY 
			CASE 
				WHEN j.score::NUMERIC BETWEEN 10.00 AND 19.99 THEN 'slide'
				ELSE 'notslide'
			END
	`).Rows()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get max scores"})
		return
	}

	defer rows.Close()

	for rows.Next() {
		var maxScore struct {
			RangeLabel string
			MaxScore   float64
		}
		err := rows.Scan(&maxScore.RangeLabel, &maxScore.MaxScore)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan max score"})
			return
		}
		maxScores = append(maxScores, maxScore)
	}

	utils.JSONResponse(c, http.StatusOK, maxScores)

}

func GetJobByIDController(c *gin.Context) {
	jobID := c.Param("id")

	if jobID == "" {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Job ID is required"})
		return
	}

	job, err := services.GetJobByID(jobID)
	if err != nil {
		if err.Error() == "job not found" {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Job not found"})
		} else {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve job"})
		}
		return
	}

	utils.JSONResponse(c, http.StatusOK, job)
}

func UpdateJobTitleMedia(c *gin.Context) {
	// Get job ID from URL parameter
	jobID := c.Param("id")

	// Check if the job exists
	var existingJob jobs.Job
	if err := utils.DB.First(&existingJob, "id = ?", jobID).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	// Get the title media file from the form
	formData, err := c.MultipartForm()
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	files := formData.File["titleMedia"]
	if len(files) == 0 {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "No title media file provided"})
		return
	}

	file := files[0]

	// Initialize S3 service
	s3Service := services.NewS3Service()

	// Delete the old file if it exists in S3
	if existingJob.TitleMedia != "" {
		// Extract filename from the URL
		parts := strings.Split(existingJob.TitleMedia, "/")
		oldFileName := ""
		if len(parts) > 0 {
			oldFileName = parts[len(parts)-1]
		}

		if oldFileName != "" {
			if err := s3Service.DeleteFile(oldFileName, "title_media"); err != nil {
				// Log error but continue - don't fail if we can't delete the old file
				fmt.Printf("Warning: failed to delete old title media file from S3: %v\n", err)
			}
		}
	}

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to open uploaded file"})
		return
	}
	defer src.Close()

	// Create a new filename using UUID
	fileID := uuid.New()
	fileName := fileID.String() + filepath.Ext(file.Filename)

	// Upload file to S3
	fileURL, err := s3Service.UploadFile(src, fileName, "title_media")
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to upload title media to S3: " + err.Error()})
		return
	}

	// Update the job with the new title media URL
	existingJob.TitleMedia = fileURL
	existingJob.UpdatedAt = time.Now()
	existingJob.UpdatedBy = "admin"

	// Save the updated job to the database
	if err := utils.DB.Save(&existingJob).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update job title media"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Job title media updated successfully",
		"data": gin.H{
			"id":         existingJob.ID,
			"titleMedia": existingJob.TitleMedia,
		},
	})
}

func DeleteJobTitleMedia(c *gin.Context) {
	// Get job ID from URL parameter
	jobID := c.Param("id")

	// Check if the job exists
	var existingJob jobs.Job
	if err := utils.DB.First(&existingJob, "id = ?", jobID).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	// Check if the job has a title media to delete
	if existingJob.TitleMedia == "" {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Job has no title media to delete"})
		return
	}

	// Initialize S3 service
	s3Service := services.NewS3Service()

	// Extract filename from the URL
	parts := strings.Split(existingJob.TitleMedia, "/")
	fileName := ""
	if len(parts) > 0 {
		fileName = parts[len(parts)-1]
	}

	// Delete the file from S3
	if fileName != "" {
		if err := s3Service.DeleteFile(fileName, "title_media"); err != nil {
			utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to delete title media from S3: " + err.Error()})
			return
		}
	}

	// Update the job to remove the title media reference
	existingJob.TitleMedia = ""
	existingJob.UpdatedAt = time.Now()
	existingJob.UpdatedBy = "admin"

	// Save the updated job to the database
	if err := utils.DB.Save(&existingJob).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to update job record"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Job title media deleted successfully",
		"data": gin.H{
			"id": existingJob.ID,
		},
	})
}

func GetIsLike(c *gin.Context) {
	userId := c.Query("userId")
	if userId == "" {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	jobsData, err := services.GetJobIsLike(userId)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to retrieve liked jobs"})
		return
	}

	if jobsData == nil {
		jobsData = []models.JobResponse{}
	}

	utils.JSONResponse(c, http.StatusOK, jobsData)
}
