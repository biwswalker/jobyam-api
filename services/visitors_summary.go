package services

import (
	"job-connect-api/models"
	"job-connect-api/utils"
	"github.com/google/uuid"
)

func GetAllVisitorsSummary() ([]models.VisitorsSummary, error) {
	var summaries []models.VisitorsSummary
	err := utils.DB.Order("date desc").Find(&summaries).Error
	return summaries, err
}

func GetVisitorsSummaryByID(id uuid.UUID) (*models.VisitorsSummary, error) {
	var summary models.VisitorsSummary
	err := utils.DB.First(&summary, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &summary, nil
}

func CreateVisitorsSummary(summary *models.VisitorsSummary) error {
	return utils.DB.Create(summary).Error
}

// IncrementVisitorsSummary increments website_count or application_count for today
func IncrementVisitorsSummary(key string) error {
	db := utils.DB
	today := utils.TodayDate()
	var summary models.VisitorsSummary
	err := db.Where("date = ?", today).First(&summary).Error
	if err != nil {
		if err.Error() == "record not found" || err.Error() == "gorm: record not found" {
			summary.Date = today
			if key == "web" {
				summary.WebsiteCount = 1
			} else if key == "app" {
				summary.ApplicationCount = 1
			}
			return db.Create(&summary).Error
		}
		return err
	}
	if key == "web" {
		summary.WebsiteCount++
	} else if key == "app" {
		summary.ApplicationCount++
	}
	return db.Model(&summary).Updates(map[string]interface{}{
		"website_count":      summary.WebsiteCount,
		"application_count":  summary.ApplicationCount,
		"updated_at":         db.NowFunc(),
	}).Error
}

func UpdateVisitorsSummary(id uuid.UUID, update *models.VisitorsSummary) error {
	return utils.DB.Model(&models.VisitorsSummary{}).Where("id = ?", id).Updates(update).Error
}

func DeleteVisitorsSummary(id uuid.UUID) error {
	return utils.DB.Delete(&models.VisitorsSummary{}, "id = ?", id).Error
}
