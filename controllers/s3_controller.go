package controllers

import (
	"fmt"
	"io"
	"job-connect-api/services"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type S3Controller struct {
	S3Service *services.S3Service
}

func NewS3Controller(s3Service *services.S3Service) *S3Controller {
	return &S3Controller{
		S3Service: s3Service,
	}
}

// UploadFileController ควบคุมการอัพโหลดไฟล์
func (c *S3Controller) UploadFileController(ctx *gin.Context) {
	file, fileHeader, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": true, "message": "File is required"})
		return
	}

	imageID := uuid.New()
	fileName := imageID.String() + filepath.Ext(fileHeader.Filename)

	filePath, err := c.S3Service.UploadFile(file, fileName, "images")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": fmt.Sprintf("Error uploading file: %s", err)})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "File uploaded successfully!",
		"data": map[string]string{
			"fileName": fileHeader.Filename,
			"filePath": filePath,
		},
	})
}

// GetFileController ควบคุมการดึงไฟล์
func (c *S3Controller) GetFileController(ctx *gin.Context) {
	fileKey := ctx.Param("key")
	if fileKey == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": true, "message": "File key is required"})
		return
	}

	fileData, err := c.S3Service.GetFile(fileKey, "images")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": fmt.Sprintf("Error getting file: %s", err)})
		return
	}
	defer fileData.Close()

	// ตั้งค่า Content-Type ตามชนิดของไฟล์
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileKey))
	// ส่งไฟล์กลับไปยัง client
	_, err = io.Copy(ctx.Writer, fileData)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": fmt.Sprintf("Error streaming file: %s", err)})
		return
	}
}

// DeleteFileController ควบคุมการลบไฟล์
func (c *S3Controller) DeleteFileController(ctx *gin.Context) {
	fileKey := ctx.Param("key")
	if fileKey == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": true, "message": "File key is required"})
		return
	}

	err := c.S3Service.DeleteFile(fileKey, "images")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": fmt.Sprintf("Error deleting file: %s", err)})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "File deleted successfully!",
	})
}

// UpdateFileController ควบคุมการอัพเดทไฟล์
func (c *S3Controller) UpdateFileController(ctx *gin.Context) {
	oldFileKey := ctx.Param("key")
	if oldFileKey == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": true, "message": "Old file key is required"})
		return
	}

	file, fileHeader, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": true, "message": "New file is required"})
		return
	}

	imageID := uuid.New()
	fileName := imageID.String() + filepath.Ext(fileHeader.Filename)

	filePath, err := c.S3Service.UpdateFile(oldFileKey, file, fileName, "images")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": fmt.Sprintf("Error updating file: %s", err)})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "File updated successfully!",
		"data": map[string]string{
			"fileName": fileName,
			"filePath": filePath,
		},
	})
}

// ListFilesController ควบคุมการแสดงรายการไฟล์
func (c *S3Controller) ListFilesController(ctx *gin.Context) {
	// Get prefix from query parameter or use default
	prefix := ctx.Query("prefix")

	fileURLs, err := c.S3Service.ListFiles(prefix)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": fmt.Sprintf("Error listing files: %s", err)})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"error":   false,
		"message": "Files listed successfully!",
		"data":    fileURLs,
		"prefix":  prefix,
	})
}

func (c *S3Controller) DownloadFileController(ctx *gin.Context) {
	bucket := ctx.Param("bucket")
	fileKey := ctx.Param("key")
	if fileKey == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": true, "message": "File key is required"})
		return
	}

	fileData, err := c.S3Service.GetFile(fileKey, bucket)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": fmt.Sprintf("Error getting file: %s", err)})
		return
	}
	defer fileData.Close()

	// ตั้งค่า Content-Type ตามชนิดของไฟล์
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileKey))
	// ส่งไฟล์กลับไปยัง client
	_, err = io.Copy(ctx.Writer, fileData)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": true, "message": fmt.Sprintf("Error streaming file: %s", err)})
		return
	}
}
