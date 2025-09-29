package controllers

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"job-connect-api/entity/jobs"
	"job-connect-api/entity/logs"
	"job-connect-api/entity/planMasterPackage"
	"job-connect-api/entity/users"
	"job-connect-api/models"
	"job-connect-api/services"
	"job-connect-api/utils"
	"log"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GetPlanMastersByJobAndUser(c *gin.Context) {
	userIDParam := c.Query("userID")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userIDParam,
			ActionType: utils.ActionGetUserPlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userIDParam,
				"error":   err.Error(),
				"message": "Invalid UserID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid UserID"})
		return
	}

	// ดึงข้อมูลจากตาราง plan_master_models พร้อม JOIN กับ template_masters เพื่อเอา plan_name และ sequence
	var result []models.PlanMaster
	if err := utils.DB.Table("plan_master_models pm").
		Select(`
        pm.*,
        pm.name AS plan_name,
        mj.user_id,
        mj.job_id,
        COALESCE(NULLIF(pm.s_id, ''), '0')::INTEGER AS s_id_int
    `).
		Joins("JOIN map_user_jobs mj ON mj.id = pm.map_user_job_id").
		Joins("LEFT JOIN template_masters tm ON tm.id = pm.template_master_id").
		Where("mj.user_id = ?", userID).
		Where("pm.active = ?", false).
		Where("mj.status = ?", true).
		Order("pm.template_master_id ASC").
		Find(&result).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userIDParam,
			ActionType: utils.ActionGetUserPlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": userIDParam,
				"error":   err.Error(),
				"message": "Failed to retrieve PlanMasters",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve PlanMasters"})
		return
	}

	if len(result) <= 0 {
		services.CreateLog(&logs.AdminLogs{
			Username:   userIDParam,
			ActionType: utils.ActionGetUserPlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request":  userIDParam,
				"response": []any{},
				"message":  "No PlanMasters found",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusOK, []any{})
		return
	}

	groupedPlans := make(map[uuid.UUID]*models.PlanResponse)
	templateHasSubItems := make(map[uuid.UUID]bool)

	for _, pm := range result {
		if pm.SID != "" {
			templateHasSubItems[pm.TemplateMasterID] = true
		}
	}

	for _, pm := range result {
		if _, exists := groupedPlans[pm.TemplateMasterID]; !exists {
			planID := pm.ID
			if templateHasSubItems[pm.TemplateMasterID] {
				planID = uuid.New()
			}

			groupedPlans[pm.TemplateMasterID] = &models.PlanResponse{
				ID:               planID,
				JobID:            pm.JobID,
				MapUserJobId:     pm.MapUserJobId,
				TemplateMasterID: pm.TemplateMasterID,
				PlanName:         pm.PlanName,
				Detail:           pm.Detail,
				DetailDate:       pm.DetailDate,
				Sequence:         pm.Sequence,
				AttractFileDate:  pm.AttractFileDate,
				Status:           pm.Status,
				FileDownload:     pm.FileDownload,
				Templates:        []models.Template{},
			}
		}

		if pm.SID != "" {
			groupedPlans[pm.TemplateMasterID].Templates = append(groupedPlans[pm.TemplateMasterID].Templates, models.Template{
				ID:              pm.ID,
				SID:             pm.SIDINT,
				Detail:          pm.Detail,
				SubDetail:       pm.SubDetail,
				AttractFile:     pm.AttractFile,
				NameAttractFile: pm.NameAttractFile, // เพิ่มบรรทัดนี้
				DetailDate:      pm.DetailDate,
				AttractFileDate: pm.AttractFileDate,
				Status:          pm.Status,
				FileDownload:    pm.FileDownload, // fileDownload

			})
		}
	}

	var plans []models.PlanResponse

	for _, group := range groupedPlans {
		sort.Slice(group.Templates, func(i, j int) bool {
			return group.Templates[i].SID < group.Templates[j].SID
		})

		if len(group.Templates) > 0 {
			allTemplatesComplete := true
			for _, template := range group.Templates {
				if !template.Status {
					allTemplatesComplete = false
					break
				}
			}

			group.Status = allTemplatesComplete
		}

		plans = append(plans, *group)
	}
	sort.Slice(plans, func(i, j int) bool {
		return plans[i].Sequence < plans[j].Sequence
	})

	services.CreateLog(&logs.AdminLogs{
		Username:   userIDParam,
		ActionType: utils.ActionGetUserPlanMaster,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  userIDParam,
			"response": plans,
			"message":  "Plans retrieved successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})
	utils.JSONResponse(c, http.StatusOK, plans)
}

func CreatePlanMasterAdd(c *gin.Context) {
	var input struct {
		MapUserJobId string `json:"mapUserJobId" binding:"required"`
		PlanName     string `json:"planName" binding:"required"`
		Status       bool   `json:"status"`
		Sequence     int    `json:"sequence" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionCreatePlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Failed to create PlanMaster",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload: " + err.Error()})
		return
	}

	// Use the service to create the plan master with sequence handling
	planMasterService := services.NewPlanMasterService(utils.DB)
	newPlanMaster, err := planMasterService.CreatePlanMaster(
		input.MapUserJobId,
		input.PlanName,
		input.Status,
		input.Sequence,
	)

	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionCreatePlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Failed to create PlanMaster",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create PlanMaster: " + err.Error()})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   "",
		ActionType: utils.ActionCreatePlanMaster,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  input,
			"response": newPlanMaster,
			"message":  "PlanMaster created successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})

	// Respond with the created plan master
	utils.JSONResponse(c, http.StatusCreated, gin.H{
		"message": "PlanMaster created successfully",
		"data":    newPlanMaster,
	})
}

func CreatePlanMasterAddSub(c *gin.Context) {
	// รับข้อมูลจาก JSON Payload
	var input struct {
		MapUserJobId     string    `json:"mapUserJobId" binding:"required"`
		TemplateMasterID string    `json:"templateMasterID" binding:"required"`
		Detail           string    `json:"detail" binding:"required"`
		SubDetail        string    `json:"subDetail" binding:"required"`
		AttractFile      string    `json:"attractFile"`
		DetailDate       time.Time `json:"detailDate"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// ตรวจสอบว่า MapUserJobId และ TemplateMasterID เป็น UUID ที่ถูกต้อง
	mapUserJobId, err := uuid.Parse(input.MapUserJobId)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid MapUserJobId"})
		return
	}

	templateMasterID, err := uuid.Parse(input.TemplateMasterID)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid TemplateMasterID"})
		return
	}

	// สร้าง service สำหรับจัดการ PlanMaster
	planMasterService := services.NewPlanMasterService(utils.DB)

	// เรียกใช้ service เพื่อสร้างหรืออัปเดต PlanMaster
	planMaster, err := planMasterService.CreatePlanMasterAddSub(
		mapUserJobId,
		templateMasterID,
		input.Detail,
		input.SubDetail,
		input.AttractFile,
		input.DetailDate,
	)

	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create/update PlanMaster: " + err.Error()})
		return
	}

	// ตรวจสอบ MapUserJob สำหรับการสร้างการแจ้งเตือน
	var mapUserJob users.MapUserJob
	if err := utils.DB.First(&mapUserJob, "id = ?", input.MapUserJobId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.JSONResponse(c, http.StatusNotFound, []string{"MapUserJob not found"})
		} else {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve MapUserJob"})
		}
		return
	}

	// ตรวจสอบว่า TemplateMasterID มีอยู่จริง
	var templateMaster jobs.TemplateMaster
	if err := utils.DB.First(&templateMaster, "id = ?", templateMasterID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.JSONResponse(c, http.StatusNotFound, []string{"Template Master not found"})
		} else {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve Template Master"})
		}
		return
	}

	// ดึงข้อมูล job เพิ่มเติมเพื่อใช้ในการแจ้งเตือน
	var job jobs.Job
	if err := utils.DB.First(&job, "id = ?", mapUserJob.JobID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	// สร้างการแจ้งเตือน
	if err := CreateNotification(c,
		mapUserJob.UserID,
		planMaster.ID,
		job.CompanyID,
		input.Detail+" "+input.SubDetail,
		"job",
		"admin",
		fmt.Sprintf("อยู่ในขั้นตอน %s", templateMaster.PlanName),
	); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create notification"})
		return
	}

	// ตอบกลับด้วยข้อมูลที่สร้างหรืออัปเดต
	statusCode := http.StatusCreated
	message := "PlanMaster created successfully"

	// ถ้าเป็นการอัปเดต (ไม่ได้สร้างใหม่) ให้ใช้ StatusOK แทน
	if planMaster.CreatedAt.Format(time.RFC3339) != planMaster.UpdatedAt.Format(time.RFC3339) {
		statusCode = http.StatusOK
		message = "PlanMaster updated successfully"
	}

	utils.JSONResponse(c, statusCode, gin.H{
		"message": message,
		"data":    planMaster,
	})
}

func CreatePlanMasters(c *gin.Context) {
	var input struct {
		MapUserJobId string `json:"id" binding:"required"`
		Assigned     string `json:"assigned" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.Assigned,
			ActionType: utils.ActionCreatePlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Invalid request payload",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	mapUserJobId, err := uuid.Parse(input.MapUserJobId)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.Assigned,
			ActionType: utils.ActionCreatePlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Invalid MapUserJobId",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid MapUserJobId"})
		return
	}

	planMasterService := services.NewPlanMasterService(utils.DB)
	planMasters, err := planMasterService.CreatePlanMasters(mapUserJobId, input.Assigned)
	if err != nil {
		// ตรวจสอบประเภทของข้อผิดพลาด
		if err == gorm.ErrRecordNotFound {
			services.CreateLog(&logs.AdminLogs{
				Username:   input.Assigned,
				ActionType: utils.ActionCreatePlanMaster,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": input,
					"error":   err.Error(),
					"message": "MapUserJob or Job not found",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
			})
			utils.JSONResponse(c, http.StatusNotFound, []string{"MapUserJob or Job not found"})
			return
		}

		services.CreateLog(&logs.AdminLogs{
			Username:   input.Assigned,
			ActionType: utils.ActionCreatePlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Failed to create PlanMaster records",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create PlanMaster records: " + err.Error()})
		return
	}

	if planMasters == nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.Assigned,
			ActionType: utils.ActionCreatePlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   "MapUserJob status is already true",
				"message": "MapUserJob status is already true",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusSuccess,
		})
		utils.JSONResponse(c, http.StatusCreated, []string{"MapUserJob status is already true"})
		return
	}

	var mapUserJob users.MapUserJob
	if err := utils.DB.First(&mapUserJob, "id = ?", mapUserJobId).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.Assigned,
			ActionType: utils.ActionCreatePlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "MapUserJob not found",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusNotFound, []string{"MapUserJob not found"})
		return
	}

	var job jobs.Job
	if err := utils.DB.First(&job, "id = ?", mapUserJob.JobID).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.Assigned,
			ActionType: utils.ActionCreatePlanMaster,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Job not found",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusNotFound, []string{"Job not found"})
		return
	}

	if err := CreateNotification(c,
		mapUserJob.UserID,
		planMasters[0].ID,
		job.CompanyID,
		"สนใจวันที่ "+planMasters[0].DetailDate.Format("2006-01-02"),
		"job",
		"admin",
		fmt.Sprintf("อยู่ในขั้นตอน %s", "เพิ่มแผนงานใหม่"),
	); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.Assigned,
			ActionType: utils.ActionNotify,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Failed to create notification",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create notification"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   input.Assigned,
		ActionType: utils.ActionCreatePlanMaster,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": input,
			"data":    planMasters,
			"message": "PlanMaster successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})

	utils.JSONResponse(c, http.StatusCreated, gin.H{
		"message": "PlanMaster successfully",
	})
}

func UpdatePlanMasterStatusAll(c *gin.Context) {
	var input struct {
		MapUserJobId string `json:"mapUserJobId"`
		Status       bool   `json:"status"`
	}

	// Debug JSON Payload
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// ตรวจสอบว่า MapUserJobId เป็น UUID ที่ถูกต้อง
	mapUserJobId, err := uuid.Parse(input.MapUserJobId)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid MapUserJobId"})
		return
	}

	// ค้นหา PlanMaster ทั้งหมดที่เกี่ยวข้องกับ MapUserJobId
	var planMasters []planMasterPackage.PlanMasterModel
	if err := utils.DB.Where("map_user_job_id = ?", mapUserJobId).Find(&planMasters).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve PlanMasters"})
		return
	}

	// ตรวจสอบว่าพบ PlanMaster หรือไม่
	if len(planMasters) == 0 {
		utils.JSONResponse(c, http.StatusNotFound, []string{"No PlanMasters found for the given MapUserJobId"})
		return
	}

	// อัปเดตฟิลด์ Status ของ PlanMaster ทั้งหมด
	for i := range planMasters {
		if input.Status {
			planMasters[i].Active = false
		} else {
			planMasters[i].Active = true
		}
		planMasters[i].UpdatedAt = time.Now()
		if err := utils.DB.Model(&planMasters).Select("active", "UpdatedAt").Updates(planMasters[i]).Error; err != nil {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update PlanMasters Active field"})
			return
		}
	}
	// เรียกใช้ฟังก์ชัน UpdateMapUserJobStatus เพื่ออัปเดต Status
	updateInput := struct {
		ID       uuid.UUID `json:"id"`
		Status   bool      `json:"status"`
		Assigned string    `json:"assigned"`
	}{
		ID:     mapUserJobId,
		Status: input.Status,
	}
	// เรียกใช้ฟังก์ชัน UpdateMapUserJobStatus
	if err := UpdateMapUserJobStatusInternal(c, updateInput); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update MapUserJob status"})
		return
	}
	// ตอบกลับด้วยข้อมูลที่อัปเดตแล้ว
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "PlanMaster statuses updated successfully",
		"data":    planMasters,
	})
}

func UpdatePlanMasterStatus(c *gin.Context) {
	idParam := c.Param("id")

	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid PlanMaster ID"})
		return
	}

	fmt.Println("Content-Type:", c.Request.Header.Get("Content-Type"))

	rawData, err := io.ReadAll(c.Request.Body)
	if err != nil {
		fmt.Println("Error reading request body:", err)
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Error reading request body"})
		return
	}

	c.Request.Body = io.NopCloser(bytes.NewBuffer(rawData))

	var input struct {
		Status   bool   `json:"status"`
		Assigned string `json:"assigned"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		fmt.Println("JSON binding error:", err)
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload: " + err.Error()})
		return
	}

	planMasterService := services.NewPlanMasterService(utils.DB)
	planMaster, err := planMasterService.UpdatePlanMasterStatus(id, input.Status)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"PlanMaster not found"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update PlanMaster: " + err.Error()})
		return
	}

	assignedUser, err := planMasterService.GetUserByID(planMaster.MapUserJobId)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to get assigned user: " + err.Error()})
		return
	}

	statusText := planMaster.Name + " อยู่ระหว่างดำเนินการ"
	if planMaster.Status {
		statusText = planMaster.Name + " ดำเนินการผ่านแล้ว"
	}

	if err := CreateNotification(c,
		assignedUser.UserID,
		planMaster.ID,
		planMaster.MapUserJobId,
		statusText,
		"job",
		input.Assigned,
		planMaster.Name,
	); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create notification"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, planMaster)
}

func UpdatePlanMasterNameInternal(planMaster *planMasterPackage.PlanMasterModel, name string) error {
	planMaster.Name = name
	planMaster.UpdatedAt = time.Now()

	if err := utils.DB.Save(planMaster).Error; err != nil {
		return err
	}
	return nil
}

func UpdatePlanMasterName(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid PlanMaster ID"})
		return
	}

	var input struct {
		Name string `json:"planName" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	var planMaster planMasterPackage.PlanMasterModel
	if err := utils.DB.First(&planMaster, "id = ?", id).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, []string{"PlanMaster not found"})
		return
	}

	// Use the service function to update PlanMaster
	if err := UpdatePlanMasterNameInternal(&planMaster, input.Name); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update PlanMaster"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "PlanMaster updated successfully",
		"data":    planMaster,
	})
}

func UpdatePlanMasterDetailInternal(planMaster *planMasterPackage.PlanMasterModel, detail string, detailDate *time.Time, sequence int, sid string) error {
	planMaster.Detail = detail
	planMaster.DetailDate = detailDate
	planMaster.Sequence = sequence
	planMaster.SID = sid
	planMaster.UpdatedAt = time.Now()

	if err := utils.DB.Save(planMaster).Error; err != nil {
		return err
	}
	return nil
}

func UpdatePlanMasterDetail(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid PlanMaster ID"})
		return
	}

	var input struct {
		Detail     string     `json:"detail" binding:"required"`
		DetailDate *time.Time `json:"detailDate"`
		Sequence   int        `json:"sequence"`
		SID        string     `json:"sid"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		fmt.Println("JSON binding error:", err)
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	var planMaster planMasterPackage.PlanMasterModel
	if err := utils.DB.First(&planMaster, "id = ?", id).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, []string{"PlanMaster not found"})
		return
	}

	// Use the service function to update PlanMaster
	if err := UpdatePlanMasterDetailInternal(&planMaster, input.Detail, input.DetailDate, input.Sequence, input.SID); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update PlanMaster"})
		return
	}

	planMasterService := services.NewPlanMasterService(utils.DB)
	assignedUser, err := planMasterService.GetUserByID(planMaster.MapUserJobId)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to get assigned user: " + err.Error()})
		return
	}

	statusText := fmt.Sprintf("%s %s", input.Detail, input.DetailDate.Format("2006-01-02"))
	if input.SID != "" {
		statusText = fmt.Sprintf("%s %s", input.Detail, input.DetailDate.Format("2006-01-02"))
	}

	planName := fmt.Sprintf("%d. %s", input.Sequence, planMaster.Name)
	if input.SID != "" {
		planName = fmt.Sprintf("%s. %s", input.SID, planMaster.SubDetail)
	}

	if err := CreateNotification(c,
		assignedUser.UserID,
		planMaster.ID,
		planMaster.MapUserJobId,
		statusText,
		"job",
		"admin",
		planName,
	); err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to create notification"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "PlanMaster updated successfully",
		"data":    planMaster,
	})
}

func UpdatePlanMasterSubDetail(c *gin.Context) {
	// println("UpdatePlanMasterSubDetail")

	// รับ ID จาก URL Parameter
	idParam := c.Param("id")

	// แปลง ID เป็น UUID
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid PlanMaster ID"})
		return
	}

	// รับข้อมูล SubDetail จาก JSON Payload
	var input struct {
		SubDetail string `json:"subDetail" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// ค้นหา PlanMaster ในฐานข้อมูล
	var planMaster planMasterPackage.PlanMasterModel
	if err := utils.DB.First(&planMaster, "id = ?", id).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, []string{"PlanMaster not found"})
		return
	}

	// อัปเดตฟิลด์ SubDetail
	planMaster.SubDetail = input.SubDetail
	planMaster.UpdatedAt = time.Now()

	if err := utils.DB.Save(&planMaster).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update PlanMaster"})
		return
	}

	// ตอบกลับด้วยข้อมูลที่อัปเดตแล้ว
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "PlanMaster updated successfully",
		"data":    planMaster,
	})
}

func UpdatePlanMasterActive(c *gin.Context) {
	// println("UpdatePlanMasterActive")

	// รับ ID จาก URL Parameter
	idParam := c.Param("id")

	// แปลง ID เป็น UUID
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid PlanMaster ID"})
		return
	}

	// รับข้อมูล Active จาก JSON Payload
	var input struct {
		Active string `json:"active" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid request payload"})
		return
	}

	// แปลง Active จาก string เป็น bool
	activeValue, err := strconv.ParseBool(input.Active)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid value for Active, must be 'true'หรือ 'false'"})
		return
	}

	// ค้นหา PlanMaster ในฐานข้อมูล
	var planMaster planMasterPackage.PlanMasterModel
	if err := utils.DB.First(&planMaster, "id = ?", id).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, []string{"PlanMaster not found"})
		return
	}

	// อัปเดตฟิลด์ Active
	planMaster.Active = activeValue
	planMaster.UpdatedAt = time.Now()

	if err := utils.DB.Save(&planMaster).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update PlanMaster"})
		return
	}

	// ตอบกลับด้วยข้อมูลที่อัปเดตแล้ว
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "PlanMaster updated successfully",
		"data":    planMaster,
	})
}

func UpdatePlanMasterAttractFile(c *gin.Context) {
	idParam := c.Param("id")

	id, err := uuid.Parse(idParam)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionUploadAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Invalid attract file ID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid attract file ID"})
		return
	}

	contentType := c.GetHeader("Content-Type")
	if !strings.Contains(contentType, "multipart/form-data") {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionUploadAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   contentType,
				"message": "Content-Type must be multipart/form-data",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Content-Type must be multipart/form-data"})
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionUploadAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Failed to parse multipart form",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Failed to parse multipart form"})
		return
	}

	files := form.File["file"]
	if len(files) == 0 {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionUploadAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   "No file uploaded with key 'file'",
				"message": "No file uploaded with key 'file'",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"No file uploaded with key 'file'"})
		return
	}

	file := files[0]

	var planMaster planMasterPackage.PlanMasterModel
	if err := utils.DB.First(&planMaster, "id = ?", id).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionUploadAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Upload attract file not found",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusNotFound, []string{"Upload attract file not found"})
		return
	}

	src, err := file.Open()
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionUploadAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Failed to open uploaded file",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to open uploaded file: " + err.Error()})
		return
	}
	defer src.Close()

	fileName := uuid.New().String() + "_" + file.Filename

	s3Service := services.NewS3Service()
	fileURL, err := s3Service.UploadFile(src, fileName, "planmaster")
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionUploadAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Failed to upload file to S3",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to upload file to S3: " + err.Error()})
		return
	}

	oldFileName := ""
	if planMaster.AttractFile != "" && !strings.Contains(planMaster.AttractFile, fileName) {
		parts := strings.Split(planMaster.AttractFile, "/")
		if len(parts) > 0 {
			oldFileName = parts[len(parts)-1]
		}

		if oldFileName != "" {
			go func() {
				if err := s3Service.DeleteFile(oldFileName, "planmaster"); err != nil {
					services.CreateLog(&logs.AdminLogs{
						Username:   idParam,
						ActionType: utils.ActionUploadAttractFile,
						ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
							"request": idParam,
							"error":   err.Error(),
							"message": "Failed to delete old file from S3",
						}),
						IPAddress: c.ClientIP(),
						Device:    c.Request.UserAgent(),
						Status:    utils.LogStatusFailed,
					})
					log.Printf("Failed to delete old file from S3: %v", err)
				}
			}()
		}
	}

	now := time.Now()
	planMaster.NameAttractFile = file.Filename
	planMaster.AttractFile = fileURL
	planMaster.AttractFileDate = &now
	planMaster.UpdatedAt = now

	if err := utils.DB.Save(&planMaster).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionUploadAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Failed to update PlanMaster",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update PlanMaster: " + err.Error()})
		return
	}

	var mapUserJob users.MapUserJob
	if err := utils.DB.First(&mapUserJob, "id = ?", planMaster.MapUserJobId).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionUploadAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Failed to retrieve MapUserJob for notification",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
	} else {
		var user users.User
		if err := utils.DB.First(&user, "id = ?", mapUserJob.UserID).Error; err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   idParam,
				ActionType: utils.ActionUploadAttractFile,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": idParam,
					"error":   err.Error(),
					"message": "Failed to retrieve user info for notification",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
			})
		}

		var job jobs.Job
		if err := utils.DB.First(&job, "id = ?", mapUserJob.JobID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
			return
		}
		userName := user.Name
		jobName := job.Title
		subdetail := planMaster.SubDetail
		assigned, _ := stringToUUID(mapUserJob.Assigned)
		if assigned != uuid.Nil {
			if err := CreateNotification(c,
				assigned,
				planMaster.ID,
				job.CompanyID,
				fmt.Sprintf("ผู้ใช้ %s อัพโหลดเอกสาร '%s': %s สำหรับงาน %s", userName, subdetail, file.Filename, jobName),
				"job",
				"user",
				"มีการอัพเดทเอกสาร '"+subdetail+"' จาก "+userName); err != nil {
				services.CreateLog(&logs.AdminLogs{
					Username:   idParam,
					ActionType: utils.ActionUploadAttractFile,
					ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
						"request": idParam,
						"error":   err.Error(),
						"message": "Failed to send notification to admin",
					}),
					IPAddress: c.ClientIP(),
					Device:    c.Request.UserAgent(),
					Status:    utils.LogStatusFailed,
				})
			}
		}
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   idParam,
		ActionType: utils.ActionUploadAttractFile,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": idParam,
			"message": "PlanMaster attract file updated successfully",
			"data":    planMaster,
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})

	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "PlanMaster attract file updated successfully",
		"data":    planMaster,
	})
}

func CreateJobDocument(c *gin.Context) {
	// Parse multipart form
	err := c.Request.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	// Get form values
	form := c.Request.MultipartForm
	values := form.Value

	// Validate required fields
	if len(values["name"]) == 0 || values["name"][0] == "" {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}

	// Create JobDocumentRequest from form values
	var seq *int
	if len(values["seq"]) > 0 && values["seq"][0] != "" {
		seqVal, _ := strconv.Atoi(values["seq"][0])
		seq = &seqVal
	}

	input := jobs.JobDocumentRequest{
		Name:          getFormValue(values, "name"),
		Description:   getFormValue(values, "description"),
		SampleDoc:     getFormValue(values, "sampleDoc"),
		FormTemplates: getFormValue(values, "formTemplates"),
		FileDownload:  getFormValue(values, "fileDownload"),
		Seq:           seq,
	}

	// Handle file upload
	file, fileHeader, err := c.Request.FormFile("file")
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}
	defer file.Close()

	// Upload file to S3
	s3Service := services.NewS3Service()
	fileURL, err := s3Service.UploadFile(file, fileHeader.Filename, "form")
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to upload file: " + err.Error()})
		return
	}

	// Update file download URL
	input.FileDownload = os.Getenv("AWS_S3_ENDPOINT") + fileURL

	// Create job document
	document, err := services.CreateJobDocument(input)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to create job document: " + err.Error()})
		return
	}

	utils.JSONResponse(c, http.StatusCreated, gin.H{
		"message": "Document created successfully",
		"data":    document,
	})
}

func UpdateJobDocument(c *gin.Context) {
	// Get document ID from URL parameter
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	// Check content type to determine how to parse the request
	contentType := c.GetHeader("Content-Type")
	isMultipart := strings.Contains(contentType, "multipart/form-data")

	var input jobs.JobDocumentRequest
	var file multipart.File
	var fileHeader *multipart.FileHeader

	if isMultipart {
		// Handle multipart form data
		err = c.Request.ParseMultipartForm(10 << 20) // 10 MB max
		if err != nil {
			utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Failed to parse form data: " + err.Error()})
			return
		}

		// Get form values
		form := c.Request.MultipartForm
		values := form.Value

		// Validate required fields
		if len(values["name"]) == 0 || values["name"][0] == "" {
			utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Name is required"})
			return
		}

		// Create JobDocumentRequest from form values
		var seq *int
		if len(values["seq"]) > 0 && values["seq"][0] != "" {
			seqVal, _ := strconv.Atoi(values["seq"][0])
			seq = &seqVal
		}

		input = jobs.JobDocumentRequest{
			Name:          getFormValue(values, "name"),
			Description:   getFormValue(values, "description"),
			SampleDoc:     getFormValue(values, "sampleDoc"),
			FormTemplates: getFormValue(values, "formTemplates"),
			FileDownload:  getFormValue(values, "fileDownload"),
			Seq:           seq,
		}

		// Handle file upload if present
		file, fileHeader, err = c.Request.FormFile("file")
		if err == nil {
			defer file.Close()
		}
	} else {
		// Handle JSON request
		if err := c.ShouldBindJSON(&input); err != nil {
			utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid request data: " + err.Error()})
			return
		}

		// Validate required fields for JSON request
		if input.Name == "" {
			utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Name is required"})
			return
		}
	}

	// Handle file upload if a file was provided
	if file != nil {
		s3Service := services.NewS3Service()

		// Get existing document to delete old file if it exists
		var existingDoc jobs.JobDocument
		if err := utils.DB.First(&existingDoc, id).Error; err == nil && existingDoc.FileDownload != "" {
			// Extract the file key from the URL
			oldFileKey := strings.TrimPrefix(existingDoc.FileDownload, os.Getenv("AWS_S3_ENDPOINT"))
			if err := s3Service.DeleteFile(oldFileKey, "form"); err != nil {
				log.Printf("Warning: Failed to delete old file from S3: %v", err)
			}
		}

		// Upload new file using the file directly
		// Reset file pointer to beginning in case it was read before
		if seeker, ok := file.(io.Seeker); ok {
			_, _ = seeker.Seek(0, io.SeekStart)
		}
		fileURL, err := s3Service.UploadFile(file, fileHeader.Filename, "form")
		if err != nil {
			utils.JSONResponse(c, http.StatusInternalServerError,
				gin.H{"error": "Failed to upload file: " + err.Error()})
			return
		}
		input.FileDownload = os.Getenv("AWS_S3_ENDPOINT") + fileURL
	}

	// Update job document
	document, err := services.UpdateJobDocument(id, input)
	if err != nil {
		if err == utils.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "Document not found"})
			return
		}
		log.Printf("Error updating job document: %v", err)
		utils.JSONResponse(c, http.StatusInternalServerError,
			gin.H{"error": "Failed to update job document: " + err.Error()})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Document updated successfully",
		"data":    document,
	})
}

func DeleteJobDocument(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	if err := services.DeleteJobDocument(id); err != nil {
		if err == utils.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, gin.H{"error": "Document not found"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to delete job document"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "Document deleted successfully"})
}

func DeletePlanMasterFile(c *gin.Context) {
	// รับ ID จาก URL Parameter
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionDeleteAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Invalid AttractFile ID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid AttractFile ID"})
		return
	}

	// ค้นหา PlanMaster ในฐานข้อมูล
	var planMaster planMasterPackage.PlanMasterModel
	if err := utils.DB.First(&planMaster, "id = ?", id).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionDeleteAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "AttractFile not found",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusNotFound, []string{"AttractFile not found"})
		return
	}

	// ตรวจสอบว่ามีไฟล์ในฟิลด์ AttractFile หรือไม่
	if planMaster.AttractFile == "" {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionDeleteAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   "No file to delete",
				"message": "No file to delete",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusNotFound, []string{"No file to delete"})
		return
	}

	// แยกชื่อไฟล์จาก URL
	parts := strings.Split(planMaster.AttractFile, "/")
	fileName := ""
	if len(parts) > 0 {
		fileName = parts[len(parts)-1]
	}

	// ลบไฟล์จาก S3
	s3Service := services.NewS3Service()
	if err := s3Service.DeleteFile(fileName, "planmaster"); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionDeleteAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Failed to delete file from S3",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete file from S3: " + err.Error()})
		return
	}

	now := time.Now()
	// เคลียร์ฟิลด์ AttractFile และ NameAttractFile ในฐานข้อมูล
	planMaster.AttractFile = ""
	planMaster.NameAttractFile = "" // เพิ่มบรรทัดนี้เพื่อเคลียร์ชื่อไฟล์ด้วย
	planMaster.AttractFileDate = &now
	planMaster.UpdatedAt = time.Now()

	if err := utils.DB.Save(&planMaster).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idParam,
			ActionType: utils.ActionDeleteAttractFile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idParam,
				"error":   err.Error(),
				"message": "Failed to upload file",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to upload file"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   idParam,
		ActionType: utils.ActionDeleteAttractFile,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  idParam,
			"response": planMaster,
			"message":  "File deleted and AttractFile uploaded successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "File deleted and AttractFile uploaded successfully",
	})
}

func GetJobDocuments(c *gin.Context) {
	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	searchTerm := c.Query("search")

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 10000 {
		limit = 10
	}
	offset := (page - 1) * limit

	// Build query with join to template_masters
	db := utils.DB.Table("job_document jd").
		Select("jd.*, tm.plan_name as template_name").
		Joins("LEFT JOIN template_masters tm ON jd.form_templates::uuid = tm.id::uuid")

	// Apply search filter if search term is provided
	if searchTerm != "" {
		searchPattern := "%" + searchTerm + "%%"
		db = db.Where("name ILIKE ? OR discription ILIKE ?", searchPattern, searchPattern)
	}

	// Get total count for pagination
	var total int64
	if err := db.Count(&total).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to count job documents: " + err.Error()})
		return
	}

	// Apply search filter if search term is provided
	if searchTerm != "" {
		searchPattern := "%" + searchTerm + "%%"
		db = db.Where("jd.name ILIKE ? OR jd.discription ILIKE ?", searchPattern, searchPattern)
	}

	// Apply pagination and retrieve results
	var jobDocuments []map[string]interface{}
	if err := db.Offset(offset).
		Limit(limit).
		Order("jd.seq ASC, jd.id ASC").
		Find(&jobDocuments).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, gin.H{"error": "Failed to retrieve job documents: " + err.Error()})
		return
	}

	// Calculate pagination metadata
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	// Prepare response with only required fields
	var responseData []map[string]interface{}
	for _, doc := range jobDocuments {
		responseData = append(responseData, map[string]interface{}{
			"id":            doc["id"],
			"seq":           doc["seq"],
			"name":          doc["name"],
			"description":   doc["discription"],
			"sampleDoc":     doc["sample_doc"],
			"formTemplates": doc["form_templates"],
			"fileDownload":  doc["file_download"],
			"templateName":  doc["template_name"],
		})
	}

	// Prepare response
	response := gin.H{
		"data": responseData,
		"pagination": gin.H{
			"currentPage":  page,
			"totalPages":   totalPages,
			"totalItems":   total,
			"itemsPerPage": limit,
		},
	}

	// Add search term to response if provided
	if searchTerm != "" {
		response["search"] = searchTerm
	}

	utils.JSONResponse(c, http.StatusOK, response)
}

func GetJobDocumentsByID(c *gin.Context) {
	// Get ID from URL parameter
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid JobDocument ID"})
		return
	}

	// Find the job document by ID
	var jobDocument jobs.JobDocument
	if err := utils.DB.First(&jobDocument, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.JSONResponse(c, http.StatusNotFound, []string{"JobDocument not found"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve JobDocument: " + err.Error()})
		return
	}

	utils.JSONResponse(c, http.StatusOK, jobDocument)
}

// getFormValue safely gets a value from form data with a default empty string
func getFormValue(values map[string][]string, key string) string {
	if vals, ok := values[key]; ok && len(vals) > 0 {
		return vals[0]
	}
	return ""
}

func DeletePlanMaster(c *gin.Context) {
	// Get ID from URL parameter
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid PlanMaster ID"})
		return
	}

	// Use the service to delete the plan master and update sequences
	planMasterService := services.NewPlanMasterService(utils.DB)
	if err := planMasterService.DeletePlanMasterWithSequenceUpdate(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.JSONResponse(c, http.StatusNotFound, []string{"PlanMaster not found"})
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete PlanMaster: " + err.Error()})
		return
	}

	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "PlanMaster deleted successfully",
	})
}

func CancelPlanMaster(c *gin.Context) {
	// Get ID from request body
	var input struct {
		ID      string `json:"id" binding:"required"`
		AdminId string `json:"adminId"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.AdminId,
			ActionType: utils.ActionCancelMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": utils.BuildLogJSONAny(map[string]interface{}{
					"id":      input.ID,
					"adminId": input.AdminId,
				}),
				"error":   err.Error(),
				"message": "Failed to cancel PlanMaster",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	id, err := uuid.Parse(input.ID)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.AdminId,
			ActionType: utils.ActionCancelMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": utils.BuildLogJSONAny(map[string]interface{}{
					"id":      input.ID,
					"adminId": input.AdminId,
				}),
				"error":   err.Error(),
				"message": "Invalid PlanMaster ID",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid PlanMaster ID"})
		return
	}

	// Use the service to delete the plan master and update sequences
	planMasterService := services.NewPlanMasterService(utils.DB)
	if err := planMasterService.CancelPlanMaster(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			services.CreateLog(&logs.AdminLogs{
				Username:   input.AdminId,
				ActionType: utils.ActionCancelMapUserJob,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": input.ID,
					"error":   err.Error(),
					"message": "PlanMaster not found",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
				CreatedAt: time.Now(),
			})
			utils.JSONResponse(c, http.StatusNotFound, []string{"PlanMaster not found"})
			return
		}

		services.CreateLog(&logs.AdminLogs{
			Username:   input.AdminId,
			ActionType: utils.ActionCancelMapUserJob,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": utils.BuildLogJSONAny(map[string]interface{}{
					"id":      input.ID,
					"adminId": input.AdminId,
				}),
				"error":   err.Error(),
				"message": "Failed to delete PlanMaster",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
			CreatedAt: time.Now(),
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete PlanMaster: " + err.Error()})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   input.AdminId,
		ActionType: utils.ActionCancelMapUserJob,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": utils.BuildLogJSONAny(map[string]interface{}{
				"id":      input.ID,
				"adminId": input.AdminId,
			}),
			"message": "PlanMaster deleted successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
		CreatedAt: time.Now(),
	})
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "PlanMaster deleted successfully",
	})
}

// Convert string to UUID
func stringToUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
