package services

import (
	"fmt"
	"job-connect-api/entity/jobs"
	"job-connect-api/entity/planMasterPackage"
	"job-connect-api/entity/users"
	"job-connect-api/utils"
	"strconv"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PlanMasterService struct {
	db *gorm.DB
}

func NewPlanMasterService(db *gorm.DB) *PlanMasterService {
	return &PlanMasterService{
		db: db,
	}
}

func (s *PlanMasterService) GetUserByID(id uuid.UUID) (*users.MapUserJob, error) {
	var user users.MapUserJob
	if err := s.db.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *PlanMasterService) CreatePlanMaster(mapUserJobId string, planName string, status bool, sequence int) (*planMasterPackage.PlanMasterModel, error) {
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	mapUserJobUUID, err := uuid.Parse(mapUserJobId)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	// If sequence is 2 or greater, we need to update existing sequences
	if sequence >= 2 {
		// Find all plan masters with the same mapUserJobId and sequence >= the new sequence
		var existingPlans []planMasterPackage.PlanMasterModel
		if err := tx.Where("map_user_job_id = ? AND sequence >= ?", mapUserJobUUID, sequence).Order("sequence ASC").Find(&existingPlans).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		// Update the sequence of existing plans by incrementing them
		for _, plan := range existingPlans {
			plan.Sequence = plan.Sequence + 1
			plan.UpdatedAt = time.Now()
			if err := tx.Save(&plan).Error; err != nil {
				tx.Rollback()
				return nil, err
			}
		}
	}

	// Create the new plan master
	newPlanMaster := planMasterPackage.PlanMasterModel{
		ID:               uuid.New(),
		MapUserJobId:     mapUserJobUUID,
		TemplateMasterID: uuid.New(),
		Name:             planName,
		Status:           status,
		Sequence:         sequence,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Save the new plan master
	if err := tx.Create(&newPlanMaster).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return &newPlanMaster, nil
}

func (s *PlanMasterService) DeletePlanMasterWithSequenceUpdate(planMasterID uuid.UUID) error {
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Find the plan master to be deleted to get its sequence, SID, and mapUserJobId
	var planMaster planMasterPackage.PlanMasterModel
	if err := tx.First(&planMaster, "id = ?", planMasterID).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Store the sequence, SID, and mapUserJobId for later use
	deletedSequence := planMaster.Sequence
	deletedSID := planMaster.SID
	mapUserJobId := planMaster.MapUserJobId
	templateMasterID := planMaster.TemplateMasterID

	// ตรวจสอบว่ามีค่า SID หรือไม่
	hasSID := deletedSID != ""
	if hasSID {
		// ตรวจสอบว่าเป็นข้อมูลเดียวหรือไม่
		var count int64
		if err := tx.Model(&planMasterPackage.PlanMasterModel{}).
			Where("map_user_job_id = ? AND template_master_id = ?", mapUserJobId, templateMasterID).
			Count(&count).Error; err != nil {
			tx.Rollback()
			return err
		}

		if count == 1 {
			updates := map[string]interface{}{
				"s_id":         "",
				"detail":       "",
				"sub_detail":   "",
				"attract_file": "",
				"detail_date":  nil,
				"updated_at":   time.Now(),
			}

			if err := tx.Model(&planMaster).Updates(updates).Error; err != nil {
				tx.Rollback()
				return err
			}
			return tx.Commit().Error
		}

		// Delete the plan master
		if err := tx.Delete(&planMaster).Error; err != nil {
			tx.Rollback()
			return err
		}

		// ถ้ามีค่า SID ให้อัปเดต SID แทน sequence
		var plansToUpdate []planMasterPackage.PlanMasterModel
		if err := tx.Where("map_user_job_id = ? AND template_master_id = ? AND s_id > ?",
			mapUserJobId, templateMasterID, deletedSID).Order("s_id ASC").Find(&plansToUpdate).Error; err != nil {
			tx.Rollback()
			return err
		}

		// อัปเดต SID โดยลดค่าลง 1
		for _, plan := range plansToUpdate {
			// แปลง SID จาก string เป็น int
			sidInt, err := strconv.Atoi(plan.SID)
			if err != nil {
				tx.Rollback()
				return err
			}

			// ลดค่า SID ลง 1 และแปลงกลับเป็น string
			plan.SID = strconv.Itoa(sidInt - 1)
			plan.UpdatedAt = time.Now()

			if err := tx.Save(&plan).Error; err != nil {
				tx.Rollback()
				return err
			}
		}
	} else {
		// Delete the plan master
		if err := tx.Delete(&planMaster).Error; err != nil {
			tx.Rollback()
			return err
		}
		// Find all plan masters with the same mapUserJobId and sequence > deleted sequence
		var plansToUpdate []planMasterPackage.PlanMasterModel
		if err := tx.Where("map_user_job_id = ? AND template_master_id = ? AND sequence > ?",
			mapUserJobId, templateMasterID, deletedSequence).Order("sequence ASC").Find(&plansToUpdate).Error; err != nil {
			tx.Rollback()
			return err
		}

		// Update the sequence of remaining plans by decrementing them
		for _, plan := range plansToUpdate {
			plan.Sequence = plan.Sequence - 1
			plan.UpdatedAt = time.Now()
			if err := tx.Save(&plan).Error; err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	// Commit the transaction
	return tx.Commit().Error
}

func (s *PlanMasterService) CancelPlanMaster(mapUserJobID uuid.UUID) error {
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Check if map_user_job exists and get its current status
	var mapUserJob users.MapUserJob
	if err := tx.First(&mapUserJob, "id = ?", mapUserJobID).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Log the status change
	utils.Logger.Info("Changing MapUserJob status",
		"map_user_job_id", mapUserJobID,
		"old_status", mapUserJob.Status,
		"new_status", false)

	// Update map_user_job status to false and clear assigned
	if err := tx.Model(&users.MapUserJob{}).Where("id = ?", mapUserJobID).Updates(map[string]interface{}{
		"status":   false,
		"assigned": "",
	}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Find all plan masters associated with this map_user_job_id
	var planMasters []planMasterPackage.PlanMasterModel
	if err := tx.Where("map_user_job_id = ?", mapUserJobID).Find(&planMasters).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Log and update each plan master
	for _, pm := range planMasters {
		utils.Logger.Info("Updating PlanMaster active status",
			"plan_master_id", pm.ID,
			"map_user_job_id", mapUserJobID,
			"old_active", pm.Active,
			"new_active", true)

		pm.Active = true
		pm.UpdatedAt = time.Now()
		if err := tx.Save(&pm).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

// UpdatePlanMasterStatus updates the status of a PlanMaster by ID
func (s *PlanMasterService) UpdatePlanMasterStatus(planMasterID uuid.UUID, newStatus bool) (*planMasterPackage.PlanMasterModel, error) {
	// ค้นหา PlanMaster ในฐานข้อมูล
	var planMaster planMasterPackage.PlanMasterModel
	if err := s.db.First(&planMaster, "id = ?", planMasterID).Error; err != nil {
		return nil, err
	}

	// อัปเดตเฉพาะฟิลด์ Status โดยใช้ Updates เพื่อไม่กระทบฟิลด์อื่น
	fmt.Println("Updating PlanMaster status for ID:", planMasterID, "to", newStatus)
	if err := s.db.Model(&planMaster).Updates(map[string]interface{}{
		"status":     newStatus,
		"updated_at": time.Now(),
	}).Error; err != nil {
		return nil, err
	}

	return &planMaster, nil
}

// CreatePlanMasterAddSub creates a new PlanMaster with a sub-detail or updates an existing one
func (s *PlanMasterService) CreatePlanMasterAddSub(
	mapUserJobId uuid.UUID,
	templateMasterID uuid.UUID,
	detail string,
	subDetail string,
	attractFile string,
	detailDate time.Time,
) (*planMasterPackage.PlanMasterModel, error) {
	// ตรวจสอบว่า TemplateMasterID มีอยู่จริง
	var templateMaster jobs.TemplateMaster
	if err := s.db.First(&templateMaster, "id = ?", templateMasterID).Error; err != nil {
		return nil, fmt.Errorf("template master not found: %w", err)
	}

	// ค้นหา PlanMaster ที่มี s_id = '' (ว่าง) ก่อน
	var emptyPlanMaster planMasterPackage.PlanMasterModel
	emptyPlanMasterFound := false
	if err := s.db.Where("map_user_job_id = ? AND template_master_id = ? AND (s_id = '' OR s_id IS NULL)",
		mapUserJobId, templateMasterID).First(&emptyPlanMaster).Error; err == nil {
		// พบ PlanMaster ที่มี s_id ว่าง
		emptyPlanMasterFound = true
	}

	if emptyPlanMasterFound {
		// อัพเดทข้อมูล PlanMaster ที่มีอยู่แล้วและมี s_id ว่าง
		emptyPlanMaster.Detail = detail
		emptyPlanMaster.SubDetail = subDetail
		emptyPlanMaster.AttractFile = attractFile
		emptyPlanMaster.SID = "1" // กำหนด s_id = '1'
		emptyPlanMaster.UpdatedAt = time.Now()

		// Set DetailDate with proper pointer to time.Time
		now := time.Now()
		emptyPlanMaster.DetailDate = &now

		if err := s.db.Save(&emptyPlanMaster).Error; err != nil {
			return nil, fmt.Errorf("failed to update existing PlanMaster: %w", err)
		}

		return &emptyPlanMaster, nil
	}

	// หาค่า SID สูงสุด
	var latestSID string
	if err := s.db.Model(&planMasterPackage.PlanMasterModel{}).
		Select("MAX(CASE WHEN s_id IS NULL OR s_id = '' THEN '0' ELSE s_id END)").
		Where("map_user_job_id = ? AND template_master_id = ?", mapUserJobId, templateMasterID).
		Scan(&latestSID).Error; err != nil {
		return nil, fmt.Errorf("failed to retrieve latest SID: %w", err)
	}

	// ตรวจสอบว่า latestSID มีค่าเป็น null หรือ "" และกำหนดค่าเริ่มต้น
	if latestSID == "" {
		latestSID = "0"
	}

	// แปลง latestSID เป็นตัวเลข
	latestSIDInt, err := strconv.Atoi(latestSID)
	if err != nil {
		return nil, fmt.Errorf("failed to parse SID: %w", err)
	}

	// เพิ่มค่า SID ใหม่
	newSID := strconv.Itoa(latestSIDInt + 1)

	// สร้าง PlanMaster ใหม่
	newPlanMaster := planMasterPackage.PlanMasterModel{
		ID:               uuid.New(),
		MapUserJobId:     mapUserJobId,
		TemplateMasterID: templateMasterID,
		Name:             templateMaster.PlanName,
		Sequence:         int(templateMaster.Sequence),
		SID:              newSID,
		Detail:           detail,
		SubDetail:        subDetail,
		AttractFile:      attractFile,
		Status:           false, // ค่าเริ่มต้น
		Active:           false, // ค่าเริ่มต้น
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Set DetailDate with proper pointer to time.Time
	now := time.Now()
	newPlanMaster.DetailDate = &now

	// บันทึก PlanMaster ใหม่
	if err := s.db.Create(&newPlanMaster).Error; err != nil {
		return nil, fmt.Errorf("failed to create PlanMaster: %w", err)
	}

	return &newPlanMaster, nil
}

// CreatePlanMasters creates multiple plan masters based on templates for a given map user job
func (s *PlanMasterService) CreatePlanMasters(mapUserJobId uuid.UUID, assigned string) ([]planMasterPackage.PlanMasterModel, error) {
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// ค้นหา MapUserJob ในฐานข้อมูล
	var mapUserJob users.MapUserJob
	if err := tx.First(&mapUserJob, "id = ?", mapUserJobId).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// ตรวจสอบสถานะของ MapUserJob
	if mapUserJob.Status {
		tx.Rollback()
		return nil, nil // สถานะเป็น true อยู่แล้ว
	}

	// ตรวจสอบว่ามี PlanMaster ที่เกี่ยวข้องกับ MapUserJob นี้อยู่แล้วหรือไม่
	var existingPlanMasters []planMasterPackage.PlanMasterModel
	if err := tx.Where("map_user_job_id = ?", mapUserJobId).Find(&existingPlanMasters).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// ถ้ามี PlanMaster อยู่แล้ว ให้อัปเดต active = false แทนการสร้างใหม่
	if len(existingPlanMasters) > 0 {
		// อัปเดตทุก PlanMaster ให้มี active = false
		if err := tx.Model(&planMasterPackage.PlanMasterModel{}).Where("map_user_job_id = ?", mapUserJobId).Update("active", false).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		// อัปเดตสถานะ MapUserJob
		mapUserJob.Status = true
		mapUserJob.Assigned = assigned

		if err := tx.Model(&mapUserJob).Select("Status", "Assigned").Updates(mapUserJob).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		if err := tx.Commit().Error; err != nil {
			return nil, err
		}

		return existingPlanMasters, nil
	}

	// ค้นหาข้อมูลงาน
	var job jobs.Job
	if err := tx.First(&job, "id = ?", mapUserJob.JobID).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// ดึง TemplateMaster ที่เกี่ยวข้องจากฐานข้อมูล
	var templates []struct {
		ID         uuid.UUID `json:"id"`         // ใช้ตัวพิมพ์ใหญ่สำหรับ JSON และ GORM
		PlanName   string    `json:"planName"`   // ชื่อแผน
		PlanDetail string    `json:"planDetail"` // รายละเอียดแผน
		Sequence   uint      `json:"sequence"`   // ลำดับ
	}
	if err := tx.Model(&jobs.TemplateMaster{}).
		Select("id, plan_name AS plan_name, plan_detail AS plan_detail, sequence").
		Where("? = ANY(job_type)", job.JobTypeID).
		Order("sequence ASC").
		Scan(&templates).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// สร้าง PlanMaster หลายรายการจาก TemplateMaster
	var Detail string
	var Status bool
	var planMasters []planMasterPackage.PlanMasterModel
	for _, template := range templates {
		if template.Sequence == 1 {
			Detail = "สนใจวันที่"
			Status = true
		} else {
			Detail = ""
			Status = false
		}

		// ดึงข้อมูลเอกสารงาน
		var jobDocuments []struct {
			ID           int64  `json:"id"` // เปลี่ยนจาก uuid.UUID เป็น int64 ตามชนิดข้อมูลในฐานข้อมูล
			Seq          int    `json:"seq"`
			Name         string `json:"name"`
			FileDownload string `json:"file_download"` // แก้ไขตัวอักษรตัวแรกให้เป็นตัวพิมพ์ใหญ่
		}
		if err := tx.Table("job_document").
			Select("id AS id, seq, name, file_download").
			Where("form_templates = ?", template.ID).
			Scan(&jobDocuments).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		fmt.Println("Job Documents:", jobDocuments)
		if len(jobDocuments) == 0 {
			planMaster := planMasterPackage.PlanMasterModel{
				ID:               uuid.New(),
				MapUserJobId:     mapUserJobId,
				TemplateMasterID: template.ID,
				Name:             template.PlanName,
				Detail:           Detail,
				DetailDate: func() *time.Time {
					if template.Sequence == 1 {
						now := time.Now()
						return &now
					} else {
						return nil
					}
				}(),
				Sequence:    int(template.Sequence),
				Status:      Status,
				Active:      false,
				SID:         "",
				SubDetail:   "",
				AttractFile: "",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}
			planMasters = append(planMasters, planMaster)
		}

		if len(jobDocuments) > 0 {

			for _, jobDoc := range jobDocuments {
				// สร้าง PlanMaster สำหรับแต่ละเอกสาร
				planMaster := planMasterPackage.PlanMasterModel{
					ID:               uuid.New(),
					MapUserJobId:     mapUserJobId,
					TemplateMasterID: template.ID,
					Name:             template.PlanName,
					Detail:           Detail,
					DetailDate: func() *time.Time {
						if template.Sequence == 1 {
							now := time.Now()
							return &now
						} else {
							return nil
						}
					}(),
					Sequence:     int(template.Sequence),
					Status:       Status,
					Active:       false,
					SID:          strconv.Itoa(jobDoc.Seq),
					SubDetail:    jobDoc.Name,
					FileDownload: jobDoc.FileDownload,
					AttractFile:  "",
					CreatedAt:    time.Now(),
					UpdatedAt:    time.Now(),
				}
				planMasters = append(planMasters, planMaster)
			}
		}
	}

	// บันทึก PlanMaster หลายรายการลงในฐานข้อมูล
	if err := tx.Create(&planMasters).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// อัปเดตสถานะ MapUserJob
	mapUserJob.Status = true
	mapUserJob.Assigned = assigned
	if err := tx.Model(&mapUserJob).Select("Status", "Assigned").Updates(mapUserJob).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return planMasters, nil
}
