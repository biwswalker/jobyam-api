package services

import (
	"fmt"
	"job-connect-api/entity/logs"
	"job-connect-api/utils"

	"gorm.io/gorm"
)

type AdminLogsService interface {
	CreateLog(log *logs.AdminLogs) error
	GetLogByID(id uint) (*logs.AdminLogs, error)
	GetLogs(page, limit int, username, actionType string, status logs.LogStatus) ([]logs.AdminLogs, int64, error)
	UpdateLog(log *logs.AdminLogs) error
	DeleteLog(id uint) error
}

// CreateLog creates a new admin log entry
func CreateLog(log *logs.AdminLogs) error {
	return nil
	// return utils.DB.Create(log).Error
}

// GetLogByID retrieves a log by its ID
func GetLogByID(id uint) (*logs.AdminLogs, error) {
	var log logs.AdminLogs
	err := utils.DB.First(&log, id).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

// AdminLogsWithUser represents admin logs with user information
type AdminLogsWithUser struct {
	logs.AdminLogs
	UserName string `json:"userName" gorm:"column:user_name"`
}

// GetLogs retrieves a paginated list of logs with optional filters and user information
func GetLogs(page, limit int, search, userId, actionType string, status logs.LogStatus, ipAddress, device, actionDetail, startDate, endDate string) ([]AdminLogsWithUser, int64, error) {
	var logsList []AdminLogsWithUser
	var total int64

	// Convert actionType from constant name to value if it exists
	actionType = utils.GetActionTypeValue(actionType)

	// Start with a subquery to get the total count
	countDB := utils.DB.Model(&logs.AdminLogs{}).Select("COUNT(*)")

	// Main query with join to users table
	db := utils.DB.Model(&logs.AdminLogs{}).
		Select("admin_logs.*, users.name as user_name").
		Joins("LEFT JOIN users ON users.id::text = admin_logs.username")

	// Apply general search across multiple fields if search term is provided
	if search != "" {
		db = db.Where("admin_logs.username ILIKE ? OR action_type ILIKE ? OR action_detail ILIKE ? OR ip_address::text ILIKE ? OR device ILIKE ?",
			"%"+search+"%",
			"%"+search+"%",
			"%"+search+"%",
			"%"+search+"%",
			"%"+search+"%",
		)
	}

	// Apply specific filters if provided
	if userId != "" {
		db = db.Where("users.id::text ILIKE ?", "%"+userId+"%")
	}
	if search != "" {
		db = db.Where("user_name ILIKE ?", "%"+search+"%")
	}
	if actionType != "" {
		db = db.Where("action_type = ?", actionType)
	}
	if status != "" {
		db = db.Where("admin_logs.status = ?", status)
	}
	if ipAddress != "" {
		db = db.Where("ip_address::text ILIKE ?", "%"+ipAddress+"%")
	}
	if device != "" {
		db = db.Where("device ILIKE ?", "%"+device+"%")
	}
	if actionDetail != "" {
		db = db.Where("action_detail ILIKE ?", "%"+actionDetail+"%")
	}
	if startDate != "" {
		db = db.Where("admin_logs.created_at >= ?", startDate)
	}
	if endDate != "" {
		db = db.Where("admin_logs.created_at <= ?", endDate)
	}

	// Apply the same filters to the count query
	if search != "" {
		countDB = countDB.Where("(admin_logs.username ILIKE ? OR admin_logs.action_type ILIKE ? OR admin_logs.action_detail ILIKE ? OR admin_logs.ip_address::text ILIKE ? OR admin_logs.device ILIKE ?)",
			"%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	// Apply other filters to count query
	if userId != "" {
		countDB = countDB.Where("admin_logs.username ILIKE ?", "%"+userId+"%")
	}
	if actionType != "" {
		countDB = countDB.Where("admin_logs.action_type = ?", actionType)
	}
	if status != "" {
		countDB = countDB.Where("admin_logs.status = ?", status)
	}
	if ipAddress != "" {
		countDB = countDB.Where("admin_logs.ip_address::text ILIKE ?", "%"+ipAddress+"%")
	}
	if device != "" {
		countDB = countDB.Where("admin_logs.device ILIKE ?", "%"+device+"%")
	}
	if actionDetail != "" {
		countDB = countDB.Where("admin_logs.action_detail::text ILIKE ?", "%"+actionDetail+"%")
	}
	if startDate != "" && endDate != "" {
		countDB = countDB.Where("admin_logs.created_at BETWEEN ? AND ?", startDate, endDate)
	}

	// Count total records before applying pagination
	if err := countDB.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination to the main query
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	db = db.Offset(offset).Limit(limit).Order("admin_logs.created_at DESC")

	// Execute the query
	var query = db
	err := query.Find(&logsList).Error
	if err != nil {
		return nil, 0, fmt.Errorf("error fetching logs: %v", err)
	}

	return logsList, total, nil
}

// UpdateLog updates an existing log entry
func UpdateLog(log *logs.AdminLogs) error {
	return utils.DB.Save(log).Error
}

// DeleteLog deletes a log entry by ID
func DeleteLog(id uint) error {
	return utils.DB.Delete(&logs.AdminLogs{}, id).Error
}

// Helper function to create a log entry
func LogAdminAction(db *gorm.DB, username, actionType, actionDetail, ipAddress string, status logs.LogStatus) error {
	log := &logs.AdminLogs{
		Username:     username,
		ActionType:   actionType,
		ActionDetail: actionDetail,
		IPAddress:    ipAddress,
		Status:       status,
	}
	return db.Create(log).Error
}
