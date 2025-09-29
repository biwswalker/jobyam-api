package services

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	keyMobilePackage "job-connect-api/entity/KeyMobilePackage"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type KeyMobileService struct {
	db *gorm.DB
}

func NewKeyMobileService(db *gorm.DB) *KeyMobileService {
	return &KeyMobileService{
		db: db,
	}
}

// NotificationPayload represents the structure of an iOS notification
type NotificationPayload struct {
	Aps struct {
		Alert struct {
			Title string `json:"title"`
			Body  string `json:"body"`
			Sound string `json:"sound"`
		} `json:"alert"`
		Badge int    `json:"badge"`
		Sound string `json:"sound"`
	} `json:"aps"`
	CustomData map[string]interface{} `json:"data,omitempty"`
}

// APNsAuthConfig เก็บค่าคอนฟิกสำหรับการยืนยันตัวตนกับ APNs
type APNsAuthConfig struct {
	TeamID           string // Team ID จาก Apple Developer Account
	KeyID            string // Key ID ของ APNs Auth Key
	PrivateKeyPath   string // ที่อยู่ของไฟล์ .p8 private key
	BundleID         string // Bundle ID ของแอพ
	TokenExpiryHours int    // อายุของ token (ชั่วโมง)
}

// GenerateAuthorizationToken สร้าง JWT token สำหรับ APNs authentication
func GenerateAuthorizationToken(config APNsAuthConfig) (string, error) {
	// ตรวจสอบข้อมูลที่จำเป็น
	if config.TeamID == "" || config.KeyID == "" || config.PrivateKeyPath == "" {
		return "", fmt.Errorf("team ID, key ID, and private key path are required")
	}

	// กำหนดค่าอายุ token ถ้าไม่ได้ระบุมา
	if config.TokenExpiryHours <= 0 {
		config.TokenExpiryHours = 1 // ค่าเริ่มต้น 1 ชั่วโมง
	}

	// อ่านไฟล์ private key
	privateKeyData, err := ioutil.ReadFile(config.PrivateKeyPath)
	if err != nil {
		return "", fmt.Errorf("failed to read private key file: %w", err)
	}

	// แปลงข้อมูล PEM เป็น ECDSA private key
	block, _ := pem.Decode(privateKeyData)
	if block == nil {
		return "", fmt.Errorf("failed to parse PEM block containing the private key")
	}

	// ถ้าไฟล์ .p8 ไม่ได้อยู่ในรูปแบบ PEM ต้องแปลงให้เป็น PEM ก่อน
	if block.Type != "PRIVATE KEY" && block.Type != "EC PRIVATE KEY" {
		return "", fmt.Errorf("private key is not in the expected format")
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key: %w", err)
	}

	ecdsaKey, ok := privateKey.(*ecdsa.PrivateKey)
	if !ok {
		return "", fmt.Errorf("private key is not an ECDSA key")
	}

	// สร้าง claims สำหรับ JWT token
	now := time.Now()
	claims := jwt.MapClaims{
		"iss": config.TeamID,                                                      // Team ID
		"iat": now.Unix(),                                                         // Issued at
		"exp": now.Add(time.Hour * time.Duration(config.TokenExpiryHours)).Unix(), // Expiry
	}

	// เพิ่ม bundle ID ถ้ามีการระบุ
	if config.BundleID != "" {
		// APNs ต้องการ bundleID ในรูปแบบที่เฉพาะ
		claims["aud"] = "https://api.push.apple.com" // สำหรับ production
		// claims["aud"] = "https://api.sandbox.push.apple.com" // สำหรับ development
	}

	// สร้าง JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["alg"] = "ES256"
	token.Header["kid"] = config.KeyID

	// ลงนาม token
	jwtToken, err := token.SignedString(ecdsaKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT token: %w", err)
	}

	return jwtToken, nil
}

// GetAPNsAuthToken เป็นฟังก์ชันสำหรับให้บริการอื่นๆ เรียกใช้
func (s *KeyMobileService) GetAPNsAuthToken() (string, error) {
	// Config สำหรับการสร้าง token
	// ค่าเหล่านี้ควรอ่านจาก environment variables หรือไฟล์ config
	privateKeyPath := os.Getenv("APNS_PRIVATE_KEY_PATH")
	if privateKeyPath == "" {
		log.Fatal("APNS_PRIVATE_KEY_PATH environment variable is required")
	}

	teamID := os.Getenv("APPLE_TEAM_ID")
	if teamID == "" {
		log.Fatal("APPLE_TEAM_ID environment variable is required")
	}

	keyID := os.Getenv("APNS_KEY_ID")
	if keyID == "" {
		log.Fatal("APNS_KEY_ID environment variable is required")
	}

	bundleID := os.Getenv("APP_BUNDLE_ID")
	if bundleID == "" {
		log.Fatal("APP_BUNDLE_ID environment variable is required")
	}

	config := APNsAuthConfig{
		TeamID:           teamID,
		KeyID:            keyID,
		PrivateKeyPath:   privateKeyPath,
		BundleID:         bundleID,
		TokenExpiryHours: 1,
	}

	return GenerateAuthorizationToken(config)
}

// SendIOSNotification sends a push notification to an iOS device
func (s *KeyMobileService) SendIOSNotification(userID uuid.UUID, title, message string, customData map[string]interface{}) error {
	// 1. ดึง key iOS จาก user
	keyMobile, err := s.GetKeyMobileByUserID(userID)
	if err != nil {
		return fmt.Errorf("failed to get iOS device token: %w", err)
	}

	if keyMobile.KeyIOS == "" {
		return errors.New("iOS device token not available for this user")
	}

	deviceToken := keyMobile.KeyIOS

	// 2. สร้าง payload
	var payload NotificationPayload
	payload.Aps.Alert.Title = title
	payload.Aps.Alert.Body = message
	payload.Aps.Alert.Sound = "default"
	payload.Aps.Badge = 1
	payload.Aps.Sound = "default"

	// เพิ่มข้อมูลเพิ่มเติม (ถ้ามี)
	if customData != nil {
		payload.CustomData = customData
	}

	// 3. แปลง payload เป็น JSON
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshaling notification payload: %w", err)
	}

	// 4. กำหนดค่า URL สำหรับ APNs
	// ใช้ Development หรือ Production URL ตามความเหมาะสม
	url := "https://api.sandbox.push.apple.com/3/device/" + deviceToken // Development
	// url := "https://api.push.apple.com/3/device/" + deviceToken // Production

	// 5. สร้าง HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return fmt.Errorf("error creating HTTP request: %w", err)
	}

	// 6. กำหนด headers
	// คุณต้องมี authentication token จาก Apple
	// ตาม: https://developer.apple.com/documentation/usernotifications/setting_up_a_remote_notification_server/establishing_a_token-based_connection_to_apns
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apns-topic", "com.yourcompany.yourapp") // แก้ไขเป็น bundle ID ของแอพคุณ
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "10")

	// สร้าง Authorization token
	token, err := s.GetAPNsAuthToken()
	if err != nil {
		return fmt.Errorf("failed to generate APNs auth token: %w", err)
	}

	// กำหนด Authorization header
	req.Header.Set("authorization", "bearer "+token) // ใช้ token ที่สร้างขึ้น

	// 7. ส่ง request
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending notification to APNs: %w", err)
	}
	defer resp.Body.Close()

	// 8. ตรวจสอบ response
	if resp.StatusCode != http.StatusOK {
		var responseBody map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&responseBody)
		return fmt.Errorf("APNs returned error: %d - %v", resp.StatusCode, responseBody)
	}

	return nil
}

// SendAndroidNotification sends a push notification to an Android device using Firebase Cloud Messaging
func (s *KeyMobileService) SendAndroidNotification(userID uuid.UUID, title, message string, customData map[string]interface{}) error {
	// 1. ดึง key Android จาก user
	keyMobile, err := s.GetKeyMobileByUserID(userID)
	if err != nil {
		return fmt.Errorf("failed to get Android device token: %w", err)
	}

	if keyMobile.KeyAndroid == "" {
		return errors.New("Android device token not available for this user")
	}

	deviceToken := keyMobile.KeyAndroid

	// 2. สร้าง payload สำหรับ FCM
	// FCM message format: https://firebase.google.com/docs/cloud-messaging/http-server-ref
	fcmPayload := map[string]interface{}{
		"to": deviceToken,
		"notification": map[string]interface{}{
			"title": title,
			"body":  message,
			"sound": "default",
		},
		"priority": "high",
	}

	// เพิ่มข้อมูลเพิ่มเติม (ถ้ามี)
	if customData != nil {
		fcmPayload["data"] = customData
	}

	// 3. แปลง payload เป็น JSON
	payloadBytes, err := json.Marshal(fcmPayload)
	if err != nil {
		return fmt.Errorf("error marshaling notification payload: %w", err)
	}

	// 4. กำหนดค่า URL สำหรับ Firebase Cloud Messaging API
	url := "https://fcm.googleapis.com/fcm/send"

	// 5. สร้าง HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return fmt.Errorf("error creating HTTP request: %w", err)
	}

	// 6. กำหนด headers
	req.Header.Set("Content-Type", "application/json")

	serverKey := os.Getenv("FCM_SERVER_KEY")
	req.Header.Set("Authorization", "key="+serverKey)

	// 7. ส่ง request
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending notification to FCM: %w", err)
	}
	defer resp.Body.Close()

	// 8. ตรวจสอบ response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading FCM response: %w", err)
	}

	// FCM จะส่ง HTTP 200 OK แม้ว่าการส่งข้อความจะล้มเหลว
	// ดังนั้นเราต้องตรวจสอบเนื้อหาของ response ด้วย
	var fcmResponse map[string]interface{}
	if err := json.Unmarshal(body, &fcmResponse); err != nil {
		return fmt.Errorf("error parsing FCM response: %w", err)
	}

	// ตรวจสอบจำนวนข้อความที่ส่งสำเร็จ
	if success, exists := fcmResponse["success"]; exists {
		if success.(float64) == 0 {
			// ไม่มีข้อความถูกส่งสำเร็จ
			return fmt.Errorf("FCM failed to send message: %v", fcmResponse)
		}
	} else {
		return fmt.Errorf("unexpected FCM response format: %v", fcmResponse)
	}

	return nil
}

// CreateKeyMobile creates a new key mobile record or updates an existing one
func (s *KeyMobileService) CreateKeyMobile(keyMobile *keyMobilePackage.KeyMobileModel) error {
	// ตรวจสอบว่า input ถูกต้อง
	if keyMobile == nil {
		return errors.New("key mobile data is required")
	}

	// ตรวจสอบ UserID
	if keyMobile.UserID == uuid.Nil {
		return errors.New("user ID is required")
	}

	// ตรวจสอบว่าผู้ใช้นี้มีอยู่จริง
	var userExists bool
	if err := s.db.Table("users").Select("COUNT(*) > 0").Where("id = ?", keyMobile.UserID).Scan(&userExists).Error; err != nil {
		return fmt.Errorf("error checking user existence: %w", err)
	}
	if !userExists {
		return errors.New("user not found")
	}

	// ตรวจสอบว่ามี key เดิมของ user นี้หรือไม่ ถ้ามีให้อัปเดต
	var existingKey keyMobilePackage.KeyMobileModel
	result := s.db.Where("user_id = ?", keyMobile.UserID).First(&existingKey)

	// ถ้าไม่พบข้อมูลเดิม สร้างใหม่
	if result.Error == gorm.ErrRecordNotFound {
		// กำหนด UUID ใหม่ถ้ายังไม่มี
		if keyMobile.ID == uuid.Nil {
			keyMobile.ID = uuid.New()
		}
		// กำหนดเวลาสร้าง
		keyMobile.CreatedAt = time.Now()

		// เพิ่มข้อมูลใหม่
		if err := s.db.Create(keyMobile).Error; err != nil {
			return fmt.Errorf("failed to create key mobile record: %w", err)
		}
		return nil
	}

	// ถ้าพบข้อผิดพลาดอื่นๆ นอกเหนือจาก ErrRecordNotFound
	if result.Error != nil {
		return fmt.Errorf("error checking existing key mobile: %w", result.Error)
	}

	// อัปเดตข้อมูลที่มีอยู่แล้ว
	updates := map[string]interface{}{
		"key_android": keyMobile.KeyAndroid,
		"key_ios":     keyMobile.KeyIOS,
		// ไม่อัปเดต created_at เนื่องจากเป็นข้อมูลเดิม
	}

	if err := s.db.Model(&existingKey).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update key mobile record: %w", err)
	}

	// คัดลอกข้อมูลที่อัปเดตกลับไปที่ input
	*keyMobile = existingKey
	return nil
}

// GetKeyMobileByUserID retrieves key mobile record for a specific user
func (s *KeyMobileService) GetKeyMobileByUserID(userID uuid.UUID) (*keyMobilePackage.KeyMobileModel, error) {
	if userID == uuid.Nil {
		return nil, fmt.Errorf("user ID is required")
	}

	// Check if user exists
	var exists bool
	if err := s.db.Table("users").Select("COUNT(*) > 0").Where("id = ?", userID).Scan(&exists).Error; err != nil {
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("user not found with ID: %s", userID)
	}

	// Retrieve key mobile record
	var keyMobile keyMobilePackage.KeyMobileModel
	if err := s.db.Where("user_id = ?", userID).First(&keyMobile).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("key mobile record not found for user: %s", userID)
		}
		return nil, fmt.Errorf("failed to retrieve key mobile record: %w", err)
	}

	return &keyMobile, nil
}

// UpdateKeyMobileByUserID updates key mobile record for a specific user
func (s *KeyMobileService) UpdateKeyMobileByUserID(userID uuid.UUID, keyAndroid, keyIOS string) (*keyMobilePackage.KeyMobileModel, error) {
	// ตรวจสอบ UserID
	if userID == uuid.Nil {
		return nil, errors.New("user ID is required")
	}

	// ตรวจสอบว่าผู้ใช้นี้มีอยู่จริง
	var userExists bool
	if err := s.db.Table("users").Select("COUNT(*) > 0").Where("id = ?", userID).Scan(&userExists).Error; err != nil {
		return nil, fmt.Errorf("error checking user existence: %w", err)
	}
	if !userExists {
		return nil, errors.New("user not found")
	}

	// ค้นหา record เดิม
	var keyMobile keyMobilePackage.KeyMobileModel
	result := s.db.Where("user_id = ?", userID).First(&keyMobile)

	// ถ้าไม่พบ record จะสร้างใหม่
	if result.Error == gorm.ErrRecordNotFound {
		// สร้าง record ใหม่
		newKeyMobile := keyMobilePackage.KeyMobileModel{
			ID:         uuid.New(),
			UserID:     userID,
			KeyAndroid: keyAndroid,
			KeyIOS:     keyIOS,
			CreatedAt:  time.Now(),
		}

		if err := s.db.Create(&newKeyMobile).Error; err != nil {
			return nil, fmt.Errorf("failed to create key mobile record: %w", err)
		}

		return &newKeyMobile, nil
	}

	// ถ้าพบข้อผิดพลาดอื่น
	if result.Error != nil {
		return nil, fmt.Errorf("error checking existing key mobile: %w", result.Error)
	}

	// อัพเดท record ที่มีอยู่
	updates := map[string]interface{}{
		"key_android": keyAndroid,
		"key_ios":     keyIOS,
	}

	if err := s.db.Model(&keyMobile).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to update key mobile record: %w", err)
	}

	// ดึงข้อมูลที่อัพเดทแล้ว
	var updatedKeyMobile keyMobilePackage.KeyMobileModel
	if err := s.db.Where("user_id = ?", userID).First(&updatedKeyMobile).Error; err != nil {
		return nil, fmt.Errorf("error retrieving updated key mobile record: %w", err)
	}

	return &updatedKeyMobile, nil
}

// SendNotificationToUser sends a notification to a specific user's devices (both Android and iOS)
func (s *KeyMobileService) SendNotificationToUser(userID uuid.UUID, title string, message string, customData map[string]interface{}) (int, error) {
	// 1. ดึงข้อมูล key mobile สำหรับ user นี้
	keyMobile, err := s.GetKeyMobileByUserID(userID)
	if err != nil {
		return 0, fmt.Errorf("failed to get device tokens: %w", err)
	}

	successCount := 0
	var lastError error

	// 2. ส่งไปยัง Android devices (ถ้ามี token)
	if keyMobile.KeyAndroid != "" {
		if err := s.SendAndroidNotification(userID, title, message, customData); err != nil {
			lastError = err
			log.Printf("Failed to send Android notification to user %s: %v", userID, err)
		} else {
			successCount++
			log.Printf("Android notification sent successfully to user %s", userID)
		}
	}

	// 3. ส่งไปยัง iOS devices (ถ้ามี token)
	if keyMobile.KeyIOS != "" {
		if err := s.SendIOSNotification(userID, title, message, customData); err != nil {
			lastError = err
			log.Printf("Failed to send iOS notification to user %s: %v", userID, err)
		} else {
			successCount++
			log.Printf("iOS notification sent successfully to user %s", userID)
		}
	}

	// 4. ตรวจสอบว่าส่งสำเร็จอย่างน้อย 1 อุปกรณ์หรือไม่
	if successCount == 0 {
		if lastError != nil {
			return 0, fmt.Errorf("failed to send notifications to any device: %w", lastError)
		}
		return 0, errors.New("no device tokens available for this user")
	}

	return successCount, nil
}
