package services

import (
	"job-connect-api/entity/notificationPackage"
	"job-connect-api/models"
	"job-connect-api/utils"
	"strings"
	"time"

	"fmt"

	"github.com/google/uuid"
)

type NotificationResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Type      string    `json:"type"`
	IsRead    bool      `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
}

type NotificationPaginationResponse struct {
	TotalJobCount     int64                  `json:"totalJobCount"`
	TotalSystemCount  int64                  `json:"totalSystemCount"`
	TotalAdminCount   int64                  `json:"totalAdminCount"` // Fixed field name
	UnreadJobCount    int64                  `json:"unreadJobCount"`
	UnreadSystemCount int64                  `json:"unreadSystemCount"`
	UnreadAdminCount  int64                  `json:"unreadAdminCount"` // Fixed field name
	NotiJob           []NotificationResponse `json:"notiJob"`
	NotiSystem        []NotificationResponse `json:"notiSystem"`
	NotiAdmin         []NotificationResponse `json:"notiAdmin"` // Fixed field name (capitalized first letter)
	NotiAll           []NotificationResponse `json:"notiAll"`
}

func mapNotificationToResponse(notification notificationPackage.NotificationModel) NotificationResponse {
	return NotificationResponse{
		ID:        notification.ID.String(),
		Title:     notification.Title,
		Message:   notification.Message,
		Type:      notification.Type,
		IsRead:    notification.IsRead,
		CreatedAt: notification.CreatedAt,
	}
}

func GetNotificationsWithPagination(userID string, limit, offset int) (*NotificationPaginationResponse, error) {
	// Get total counts by type
	var counts []models.NotificationCount
	if err := utils.DB.Model(&notificationPackage.NotificationModel{}).
		Select("type, count(*) as count").
		Where("user_id = ? AND type IN ?", userID, []string{"job", "system", "admin"}).
		Group("type").
		Scan(&counts).Error; err != nil {
		return nil, err
	}

	var totalJobCount, totalSystemCount, totalAdminCount int64
	for _, cnt := range counts {
		if cnt.Type == "job" {
			totalJobCount = cnt.Count
		} else if cnt.Type == "system" {
			totalSystemCount = cnt.Count
		} else if cnt.Type == "admin" {
			totalAdminCount = cnt.Count
		}
	}

	// Get unread counts by type
	var unreadCounts []models.NotificationCount
	if err := utils.DB.Model(&notificationPackage.NotificationModel{}).
		Select("type, count(*) as count").
		Where("user_id = ? AND type IN ? AND is_read = ?", userID, []string{"job", "system", "admin"}, false).
		Group("type").
		Scan(&unreadCounts).Error; err != nil {
		return nil, err
	}

	var unreadJobCount, unreadSystemCount, unreadAdminCount int64
	for _, cnt := range unreadCounts {
		if cnt.Type == "job" {
			unreadJobCount = cnt.Count
		} else if cnt.Type == "system" {
			unreadSystemCount = cnt.Count
		} else if cnt.Type == "admin" {
			unreadAdminCount = cnt.Count
		}
	}

	// Get job notifications
	var notiJob []notificationPackage.NotificationModel
	if err := utils.DB.Where("user_id = ? AND type = ?", userID, "job").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notiJob).Error; err != nil {
		return nil, err
	}

	// Get system notifications
	var notiSystem []notificationPackage.NotificationModel
	if err := utils.DB.Where("user_id = ? AND type = ?", userID, "system").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notiSystem).Error; err != nil {
		return nil, err
	}

	// Get admin notifications
	var notiAdmin []notificationPackage.NotificationModel
	if err := utils.DB.Where("user_id = ? AND type = ?", userID, "admin").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notiAdmin).Error; err != nil {
		return nil, err
	}

	var notiAll []notificationPackage.NotificationModel
	if err := utils.DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notiAll).Error; err != nil {
		return nil, err
	}

	// Map notifications to response format
	notiJobResponse := make([]NotificationResponse, len(notiJob))
	for i, notification := range notiJob {
		notiJobResponse[i] = mapNotificationToResponse(notification)
	}

	notiSystemResponse := make([]NotificationResponse, len(notiSystem))
	for i, notification := range notiSystem {
		notiSystemResponse[i] = mapNotificationToResponse(notification)
	}

	notiAdminResponse := make([]NotificationResponse, len(notiAdmin))
	for i, notification := range notiAdmin {
		notiAdminResponse[i] = mapNotificationToResponse(notification)
	}

	notiAllResponse := make([]NotificationResponse, len(notiAll))
	for i, notification := range notiAll {
		notiAllResponse[i] = mapNotificationToResponse(notification)
	}

	return &NotificationPaginationResponse{
		TotalJobCount:     totalJobCount,
		TotalSystemCount:  totalSystemCount,
		TotalAdminCount:   totalAdminCount,
		UnreadJobCount:    unreadJobCount,
		UnreadSystemCount: unreadSystemCount,
		UnreadAdminCount:  unreadAdminCount,
		NotiJob:           notiJobResponse,
		NotiSystem:        notiSystemResponse,
		NotiAdmin:         notiAdminResponse,
		NotiAll:           notiAllResponse,
	}, nil
}

func CreateNotification(userID uuid.UUID, planMasterID uuid.UUID, companyID uuid.UUID, detail, notificationType, createdBy, title string) error {
	input := notificationPackage.NotificationModel{
		ID:           uuid.New(),
		UserID:       userID,
		PlanMasterID: planMasterID,
		CompanyID:    companyID,
		Title:        title,
		Message:      detail,
		Type:         notificationType,
		IsRead:       false,
		CreatedAt:    time.Now(),
		CreatedBy:    createdBy,
	}

	return utils.DB.Create(&input).Error
}

func GetNotificationsByRole(role string, userID, companyID, jobManpowerID uuid.UUID) ([]map[string]interface{}, error) {
	var notifications []map[string]interface{}
	var query string
	var args []interface{}

	switch strings.ToLower(role) {
	case "staff":
		query = `SELECT nm.id, nm.title, nm.message, nm.is_read, nm.created_at , j.title as job_title, u."name" as user_name, muj.id as map_user_jobs, muj.user_id 
		FROM notification_models nm
		LEFT JOIN plan_master_models pmm ON pmm.id = nm.plan_master_id
		LEFT JOIN map_user_jobs muj ON muj.id = pmm.map_user_job_id
		LEFT JOIN users u  ON u.id = muj.user_id 
		LEFT JOIN jobs j ON j.id = muj.job_id
		where nm.created_by = 'user' and nm.user_id = ?
		order by nm.created_by desc`
		args = append(args, userID)
	case "owner":
		query = `SELECT nm.id, nm.title, nm.message, nm.is_read, nm.created_at , j.title as job_title, u."name" as user_name, muj.id as map_user_jobs, muj.user_id 
		FROM notification_models nm
		LEFT JOIN plan_master_models pmm ON pmm.id = nm.plan_master_id
		LEFT JOIN map_user_jobs muj ON muj.id = pmm.map_user_job_id
		LEFT JOIN users u  ON u.id = muj.user_id 
		LEFT JOIN jobs j ON j.id = muj.job_id
		where nm.created_by = 'user' and nm.company_id  = ?
		order by nm.created_by desc`
		args = append(args, companyID)
	case "manpower":
		query = `SELECT nm.id, nm.title, nm.message, nm.is_read, nm.created_at , j.title as job_title, u."name" as user_name, muj.id as map_user_jobs, muj.user_id 
		FROM notification_models nm
		LEFT JOIN plan_master_models pmm ON pmm.id = nm.plan_master_id
		LEFT JOIN map_user_jobs muj ON muj.id = pmm.map_user_job_id
		LEFT JOIN users u  ON u.id = muj.user_id 
		LEFT JOIN jobs j ON j.id = muj.job_id
		where nm.created_by = 'user' and nm.job_manpower_id  = ?
		order by nm.created_by desc`
		args = append(args, jobManpowerID)
	case "admin", "supperadmin":
		query = `SELECT nm.id, nm.title, nm.message, nm.is_read, nm.created_at , j.title as job_title, u."name" as user_name, muj.id as map_user_jobs, muj.user_id 
		FROM notification_models nm
		LEFT JOIN plan_master_models pmm ON pmm.id = nm.plan_master_id
		LEFT JOIN map_user_jobs muj ON muj.id = pmm.map_user_job_id
		LEFT JOIN users u  ON u.id = muj.user_id 
		LEFT JOIN jobs j ON j.id = muj.job_id
		where nm.created_by = 'user'
		order by nm.created_by desc`
	default:
		return nil, nil
	}

	err := utils.DB.Raw(query, args...).Scan(&notifications).Error
	if err != nil {
		return nil, err
	}
	return notifications, nil
}

func UpdateNotificationIsRead(id uuid.UUID) error {
	// ค้นหาและอัปเดต Notification
	result := utils.DB.Model(&notificationPackage.NotificationModel{}).
		Where("id = ?", id).
		Update("is_read", true)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("notification not found")
	}

	return nil
}
