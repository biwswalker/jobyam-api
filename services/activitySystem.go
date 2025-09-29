package services

import (
	"errors"
	"fmt"
	"job-connect-api/entity/activityLog"
	"job-connect-api/utils"
	"time"

	"github.com/gin-gonic/gin"
)

// AddOrUpdateActivityLog เพิ่มหรืออัปเดตข้อมูลในตาราง activity_logs
func AddOrUpdateActivityLog(request activityLog.ActivityLogRequest) error {
	// ตรวจสอบรูปแบบวันที่
	activityDate, err := time.Parse("2006-01-02", request.ActivityDate.Format("2006-01-02"))
	if err != nil {
		return errors.New("invalid date format for activityDate. Expected format: YYYY-MM-DD")
	}

	// ตรวจสอบประเภทของกิจกรรม
	if request.Category < 1 || request.Category > 4 {
		return errors.New("invalid category. Expected values: 1 (register), 2 (activity), 3 (waitJobs), 4 (view)")
	}

	// ตรวจสอบว่ามีกิจกรรมในวันเดียวกันและประเภทเดียวกันหรือไม่
	var existingLog activityLog.ActivityLogRequest
	if err := utils.DB.Where("DATE(activity_date) = ? AND category = ?", activityDate, request.Category).
		First(&existingLog).Error; err == nil {
		// หากพบกิจกรรมที่ตรงกัน ให้อัปเดต Count
		existingLog.Count += request.Count
		existingLog.UpdatedAt = time.Now()

		// ตรวจสอบการอัปเดต
		if err := utils.DB.Save(&existingLog).Error; err != nil {
			fmt.Printf("Error updating activity log: %v\n", err) // Debugging
			return errors.New("Failed to update existing activity log")
		}
		return nil
	} else {
		fmt.Printf("Error finding existing log: %v\n", err) // Debugging
	}

	// หากไม่พบกิจกรรมที่ตรงกัน ให้สร้างกิจกรรมใหม่
	newLog := activityLog.ActivityLogRequest{
		ActivityDate: activityDate,
		Category:     request.Category,
		Count:        request.Count,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := utils.DB.Create(&newLog).Error; err != nil {
		return errors.New("Failed to insert new activity log into the database")
	}

	return nil
}

// GetActivityStatsService ดึงข้อมูลสถิติของกิจกรรมตามวันที่และประเภท
func GetActivityStatsService(startDate, endDate string) (interface{}, error) {
	// ตรวจสอบรูปแบบวันที่
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, errors.New("Invalid startDate format. Expected format: YYYY-MM-DD")
	}

	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, errors.New("Invalid endDate format. Expected format: YYYY-MM-DD")
	}

	// Query ดึงข้อมูลจากฐานข้อมูล
	var stats []struct {
		ActivityDate time.Time `json:"activity_date"`
		Category     int       `json:"category"`
		Count        int       `json:"count"`
	}
	query := `
    SELECT 
        DATE(activity_date) AS activity_date,
        category,
        SUM(count) AS count
    FROM activity_log_requests
    WHERE activity_date BETWEEN ? AND ?
    GROUP BY DATE(activity_date), category
    ORDER BY DATE(activity_date) ASC, category ASC;
`

	if err := utils.DB.Raw(query, startDate, endDate).Scan(&stats).Error; err != nil {
		return nil, errors.New("Failed to retrieve activity stats")
	}

	// Debugging
	fmt.Printf("Stats: %+v\n", stats)

	// สร้าง Map สำหรับจัดกลุ่มข้อมูลตามวันที่
	dateMap := make(map[string]map[int]int)

	for _, stat := range stats {
		dateStr := stat.ActivityDate.Format("2006-01-02") // แปลงเป็น string
		if _, exists := dateMap[dateStr]; !exists {
			dateMap[dateStr] = make(map[int]int)
		}
		dateMap[dateStr][stat.Category] = stat.Count
	}

	// สร้างผลลัพธ์ที่มีวันที่ครบทุกวันในช่วงที่ระบุ
	result := []map[string]interface{}{}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		dayData := map[string]interface{}{
			"date":     dateStr,
			"register": 0,
			"activity": 0,
			"waitJobs": 0,
			"view":     0,
		}

		// เติมข้อมูลจาก dateMap ถ้ามี
		if categories, exists := dateMap[dateStr]; exists {
			for categoryID, count := range categories {
				switch categoryID {
				case 1:
					dayData["register"] = count
				case 2:
					dayData["activity"] = count
				case 3:
					dayData["waitJobs"] = count
				case 4:
					dayData["view"] = count
				}
			}
		}

		result = append(result, dayData)
	}

	return gin.H{
		"ActivityView": result,
	}, nil
}

// DeleteActivityLogService ลบข้อมูลใน activity_logs ตาม ID
func DeleteActivityLogService(id string) error {
	// ตรวจสอบว่ามีข้อมูลที่ตรงกับ ID หรือไม่
	result := utils.DB.Delete(&activityLog.ActivityLogRequest{}, "id = ?", id)
	if result.RowsAffected == 0 {
		return errors.New("Record not found")
	}

	// ตรวจสอบข้อผิดพลาดในการลบ
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// GetActivityLogByIDService ดึงข้อมูลกิจกรรมตาม ID
func GetActivityLogByIDService(id string) (*activityLog.ActivityLogRequest, error) {
	var activityLog activityLog.ActivityLogRequest

	// ค้นหาข้อมูลในฐานข้อมูลตาม ID
	if err := utils.DB.First(&activityLog, "id = ?", id).Error; err != nil {
		if err.Error() == "record not found" {
			return nil, errors.New("Record not found")
		}
		return nil, err
	}

	return &activityLog, nil
}
