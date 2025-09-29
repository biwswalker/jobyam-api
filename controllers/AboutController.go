package controllers

import (
	"job-connect-api/entity/About"
	"job-connect-api/services"
	"job-connect-api/utils"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// GetAboutByID handles the request to get an about entry by ID
func GetAboutByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	aboutService := services.NewAboutService(utils.DB)
	about, err := aboutService.GetAboutByID(id)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	utils.JSONResponse(ctx, http.StatusOK, about)
}

// GetAllAbouts handles the request to get all about entries
func GetAllAbouts(ctx *gin.Context) {
	aboutService := services.NewAboutService(utils.DB)
	abouts, err := aboutService.GetAllAbouts()
	if err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.JSONResponse(ctx, http.StatusOK, abouts)
}

// CreateAbout handles the request to create a new about entry
func CreateAbout(ctx *gin.Context) {
	var about About.AboutModel
	if err := ctx.ShouldBindJSON(&about); err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	aboutService := services.NewAboutService(utils.DB)
	err := aboutService.CreateAbout(&about)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.JSONResponse(ctx, http.StatusCreated, about)
}

func UpdateAboutImage(c *gin.Context) {
	// รับ ID ของ job จาก URL
	id := c.Param("id")
	// ตรวจสอบว่า job มีอยู่ในฐานข้อมูลหรือไม่
	var about About.AboutModel
	if err := utils.DB.First(&about, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "About not found"})
		return
	}

	// รับไฟล์ภาพจาก form-data
	formImg, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	filesImg := formImg.File["images"]
	if len(filesImg) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No images provided"})
		return
	}

	// Initialize S3 service
	s3Service := services.NewS3Service()

	// บันทึกไฟล์ภาพแต่ละไฟล์
	var createdImages []About.AboutModel
	for _, file := range filesImg {
		// เปิดไฟล์
		src, err := file.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open image file"})
			return
		}
		defer src.Close()

		imageID := uuid.New()
		fileName := imageID.String() + filepath.Ext(file.Filename)

		// อัพโหลดไฟล์ไปยัง S3
		fileURL, err := s3Service.UpdateFile(fileName, src, "articlesImg", about.ImageURL)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload image to S3: " + err.Error()})
			return
		}

		// อัปเดตเฉพาะ ImageURL ในฐานข้อมูล ไม่เปลี่ยน id
		if err := utils.DB.Model(&About.AboutModel{}).Where("id = ?", id).Update("ImageURL", fileURL).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update about image"})
			return
		}

		// ดึงข้อมูลที่อัปเดตล่าสุดมาเก็บใน createdImages
		var updated About.AboutModel
		if err := utils.DB.First(&updated, "id = ?", id).Error; err == nil {
			createdImages = append(createdImages, updated)
		}

	}

	utils.JSONResponse(c, http.StatusOK, createdImages)
}

// UpdateAbout handles the request to update an existing about entry
func UpdateAbout(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var about About.AboutModel
	if err := ctx.ShouldBindJSON(&about); err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	about.ID = id

	aboutService := services.NewAboutService(utils.DB)
	err = aboutService.UpdateAbout(&about)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.JSONResponse(ctx, http.StatusOK, about)
}

// DeleteAbout handles the request to delete an about entry
func DeleteAbout(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	aboutService := services.NewAboutService(utils.DB)
	err = aboutService.DeleteAbout(id)
	if err != nil {
		utils.JSONResponse(ctx, http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.JSONResponse(ctx, http.StatusOK, gin.H{"message": "About deleted successfully"})
}

// GetAboutsByTypeId handles retrieving about entries by type ID
func GetAboutsByTypeId(c *gin.Context) {
	db := utils.DB
	service := services.NewAboutService(db)

	typeIdStr := c.Param("typeId")
	typeId, err := strconv.Atoi(typeIdStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid type ID format"})
		return
	}

	abouts, err := service.GetAboutsByTypeId(typeId)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.JSONResponse(c, http.StatusOK, abouts)
}
