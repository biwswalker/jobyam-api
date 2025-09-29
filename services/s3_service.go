package services

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

// Helper function to get environment variable or return a default value if not set
func getEnvOrDefault(name, defaultValue string) string {
	value := os.Getenv(name)
	if value == "" {
		return defaultValue
	}
	return value
}

type S3Service struct {
	Session *session.Session
	Bucket  string
}

func NewS3Service() *S3Service {
	bucket := os.Getenv("S3_BUCKET")
	region := os.Getenv("AWS_REGION")
	accessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	secretKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
	sessionToken := ""
	endpoint := os.Getenv("AWS_S3_ENDPOINT")

	// Create a custom AWS config
	config := &aws.Config{
		Region:           aws.String(region),
		Credentials:      credentials.NewStaticCredentials(accessKey, secretKey, sessionToken),
		Endpoint:         aws.String(endpoint),
		DisableSSL:       aws.Bool(false),
		S3ForcePathStyle: aws.Bool(true),
	}

	// Create a new session with the custom config
	sess, err := session.NewSession(config)
	if err != nil {
		log.Fatal("Unable to create AWS session: ", err)
	}

	return &S3Service{
		Session: sess,
		Bucket:  bucket,
	}
}

// UploadFile อัพโหลดไฟล์ไปยัง S3
func (s *S3Service) UploadFile(file multipart.File, fileName string, dir string) (string, error) {
	s3Svc := s3.New(s.Session)
	// Log the upload request
	log.Printf("UploadFile: Uploading file: %s", fileName)

	// สร้าง unique key โดยใช้ timestamp และชื่อไฟล์
	// timestamp := fmt.Sprintf("%d", time.Now().Unix())
	fileKey := fmt.Sprintf("%s/%s", dir, fileName)

	// อ่านไฟล์เป็น bytes
	buf := new(bytes.Buffer)
	_, err := buf.ReadFrom(file)
	if err != nil {
		return "", fmt.Errorf("unable to read file: %v", err)
	}

	contentType := http.DetectContentType(buf.Bytes())
	// อัพโหลดไฟล์ไปยัง S3
	_, err = s3Svc.PutObject(&s3.PutObjectInput{
		Bucket:      aws.String(s.Bucket),
		Key:         aws.String(fileKey),
		Body:        bytes.NewReader(buf.Bytes()),
		ACL:         aws.String("public-read"),
		ContentType: aws.String(contentType), // ← จากการตรวจสอบ
	})
	if err != nil {
		return "", fmt.Errorf("unable to upload file to S3: %v", err)
	}

	// สร้าง URL สำหรับเข้าถึงไฟล์
	// fileURL := fmt.Sprintf("https://jobyam-s3.s3.ap-southeast-7.amazonaws.com/%s", image.ImageURL)
	fileURL := s.Bucket + "/" + fileKey
	return fileURL, nil
}

// GetFile ดึงไฟล์จาก S3
func (s *S3Service) GetFile(fileKey string, dir string) (io.ReadCloser, error) {
	s3Svc := s3.New(s.Session)

	// Check if fileKey is a URL
	if strings.HasPrefix(fileKey, "http") {
		parts := strings.Split(fileKey, "amazonaws.com/")
		if len(parts) > 1 {
			fileKey = parts[1] // Get everything after amazonaws.com/
		} else {
			return nil, errors.New("invalid file URL")
		}
	}

	result, err := s3Svc.GetObject(&s3.GetObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(dir + "/" + fileKey),
	})
	if err != nil {
		return nil, fmt.Errorf("unable to get file from S3: %v", err)
	}

	return result.Body, nil
}

// DeleteFile ลบไฟล์จาก S3
func (s *S3Service) DeleteFile(fileKey string, dir string) error {
	s3Svc := s3.New(s.Session)
	fileKey = fmt.Sprintf("%s/%s", dir, fileKey)
	// Log the requested key for debugging
	log.Printf("DeleteFile: Requested file key: %s", fileKey)

	// ตรวจสอบว่า fileKey เป็น URL หรือไม่
	if strings.HasPrefix(fileKey, "http") {
		// Extract the path from the URL
		parts := strings.Split(fileKey, "amazonaws.com/")
		if len(parts) > 1 {
			fileKey = parts[1] // Get everything after amazonaws.com/
		} else {
			return errors.New("invalid file URL")
		}
	}

	// ลบไฟล์จาก S3
	// Log the final key being used for S3 request
	log.Printf("DeleteFile: Final S3 key: %s", fileKey)

	_, err := s3Svc.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(fileKey),
	})
	if err != nil {
		log.Printf("DeleteFile: Error deleting object from S3: %v", err)
		return fmt.Errorf("unable to delete file from S3: %v", err)
	}

	log.Printf("DeleteFile: Successfully deleted file from S3")

	return nil
}

// UpdateFile อัพเดทไฟล์ใน S3 (ลบไฟล์เดิมและอัพโหลดไฟล์ใหม่)
func (s *S3Service) UpdateFile(oldFileKey string, newFile multipart.File, newFileName string, dir string) (string, error) {
	// ลบไฟล์เดิม (ถ้ามี)
	if oldFileKey != "" {
		err := s.DeleteFile(oldFileKey, dir)
		if err != nil {
			return "", fmt.Errorf("unable to delete old file: %v", err)
		}
	}

	// อัพโหลดไฟล์ใหม่
	return s.UploadFile(newFile, newFileName, dir)
}

// ListFiles แสดงรายการไฟล์ใน S3
func (s *S3Service) ListFiles(prefix string) ([]string, error) {
	s3Svc := s3.New(s.Session)

	// ถ้าไม่มี prefix ให้ใช้ "upload/"
	if prefix == "" {
		prefix = "uploads/"
	}
	log.Printf("ListFiles: Bucket: %s, Prefix: %s", s.Bucket, prefix)

	// ดึงรายการไฟล์จาก S3
	result, err := s3Svc.ListObjectsV2(&s3.ListObjectsV2Input{
		Bucket: aws.String(s.Bucket),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return nil, fmt.Errorf("unable to list files from S3: %v", err)
	}

	// สร้าง URLs สำหรับไฟล์ทั้งหมด
	baseURL := os.Getenv("AWS_S3_ENDPOINT")
	fileURLs := make([]string, 0, len(result.Contents))
	for _, item := range result.Contents {
		fileURL := fmt.Sprintf("%s/%s", baseURL, *item.Key)
		fileURLs = append(fileURLs, fileURL)
	}

	return fileURLs, nil
}
