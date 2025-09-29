package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"job-connect-api/entity/logs"
	"job-connect-api/entity/notificationPackage"
	"job-connect-api/entity/users"
	"job-connect-api/models"
	"job-connect-api/services"
	"job-connect-api/utils"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// boolToString converts a *bool to string ("true"/"false"), returns empty string if nil
func boolToString(b *bool) string {
	if b == nil {
		return ""
	}
	return strconv.FormatBool(*b)
}

// derefString safely dereferences a string pointer, returning empty string if nil
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func LoginUser(c *gin.Context) {
	var input struct {
		Phone    string `json:"phone" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	// Bind JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Call service to handle login logic
	response, err := services.LoginUser(input.Phone, input.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			utils.JSONResponse(c, http.StatusBadRequest, err.Error())
			return
		}
		utils.JSONResponse(c, http.StatusInternalServerError, "Internal server error")
		return
	}

	// Respond with user data
	utils.JSONResponse(c, http.StatusOK, response)
}

func LoginUserByPhone(c *gin.Context) {
	var input struct {
		Phone string `json:"phone" binding:"required"`
	}
	// Bind JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionLoginUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "phone is required",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}
	// Find user by phone
	var userEntity users.User
	if err := utils.DB.
		Preload("Role").
		Joins("LEFT JOIN roles ON users.role_id = roles.id").
		Where("users.phone = ? AND users.status = true AND LOWER(roles.name) = ?", input.Phone, "user").
		First(&userEntity).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userEntity.ID.String(),
			ActionType: utils.ActionLoginUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Invalid phone or user not found",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid phone or user not found"})
		return
	}

	// Get limit and offset from query parameters
	limitParam := c.DefaultQuery("limit", "10")  // Default limit is 10
	offsetParam := c.DefaultQuery("offset", "0") // Default offset is 0

	limit, err := strconv.Atoi(limitParam)
	if err != nil || limit <= 0 {
		services.CreateLog(&logs.AdminLogs{
			Username:   userEntity.ID.String(),
			ActionType: utils.ActionLoginUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Invalid limit value",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid limit value"})
		return
	}

	offset, err := strconv.Atoi(offsetParam)
	if err != nil || offset < 0 {
		services.CreateLog(&logs.AdminLogs{
			Username:   userEntity.ID.String(),
			ActionType: utils.ActionLoginUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Invalid offset value",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid offset value"})
		return
	}

	// Retrieve total count of notifications for the user
	var totalCount int64
	if err := utils.DB.Model(&notificationPackage.NotificationModel{}).
		Where("user_id = ?", userEntity.ID).
		Count(&totalCount).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userEntity.ID.String(),
			ActionType: utils.ActionLoginUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Failed to retrieve total count",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve total count"})
		return
	}

	// ดึงข้อมูล notifications จากฐานข้อมูล
	var notifications []notificationPackage.NotificationModel
	if err := utils.DB.Where("user_id = ?", userEntity.ID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userEntity.ID.String(),
			ActionType: utils.ActionLoginUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Failed to retrieve notifications",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve notifications"})
		return
	}

	// สร้าง response สำหรับ notifications
	var notificationsResponse []models.NotificationsResponse
	for _, notification := range notifications {
		notificationsResponse = append(notificationsResponse, models.NotificationsResponse{
			CreatedAt: notification.CreatedAt,
			Message:   notification.Message,
			Title:     notification.Title,
			Type:      notification.Type,
			IsRead:    notification.IsRead,
		})
	}

	// Map the userEntity to LoginUserResponse:
	response := models.LoginUserResponse{
		ID:             userEntity.ID,
		Name:           userEntity.Name,
		Phone:          userEntity.Phone,
		BirthDay:       userEntity.BirthDay,
		ContactName:    userEntity.ContactName,
		ContactNumber:  userEntity.ContactNumber,
		Relationship:   userEntity.Relationship,
		Status:         userEntity.Status,
		AdvisorName:    derefString(userEntity.AdvisorName),
		AdvisorNumber:  derefString(userEntity.AdvisorNumber),
		AdvisorPayment: boolToString(userEntity.AdvisorPayment),
		Notifications:  notificationsResponse,
		Role: models.RoleSimple{
			Name: userEntity.Role.Name,
		},
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userEntity.ID.String(),
		ActionType: utils.ActionLoginUser,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": input,
			"message": "Success",
			"data":    response,
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	// Respond with user data and token
	utils.JSONResponse(c, http.StatusOK, response)
}

func LoginUserAdmin(c *gin.Context) {
	var input struct {
		UserName string `json:"userName" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	// Bind JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:     "",
			ActionType:   utils.ActionLoginAdmin,
			ActionDetail: fmt.Sprintf("request: %v, error: %v", input, err.Error()),
			IPAddress:    c.ClientIP(),
			Device:       c.Request.UserAgent(),
			Status:       utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusUnauthorized, []string{err.Error()})
		return
	}

	// Call service function to handle login logic
	response, err := services.LoginUserAdmin(input.UserName, input.Password)

	// Initialize actionDetail with just the request
	logEntry := map[string]interface{}{
		"request": input,
	}

	// Only include response in logs if there's no error
	if err == nil {
		logEntry["response"] = response
	}

	// Convert to JSON string
	actionDetailBytes, err2 := json.Marshal(logEntry)
	if err2 != nil {
		log.Printf("Error creating log entry: %v", err2)
		actionDetailBytes = []byte("{}")
	}
	actionDetail := string(actionDetailBytes)

	if err != nil {
		switch err {
		case services.ErrInvalidUser:
			services.CreateLog(&logs.AdminLogs{
				Username:     "",
				ActionType:   utils.ActionLoginAdmin,
				ActionDetail: actionDetail,
				IPAddress:    c.ClientIP(),
				Device:       c.Request.UserAgent(),
				Status:       utils.LogStatusFailed,
			})
			utils.JSONResponse(c, http.StatusUnauthorized, []string{"Invalid User"})
		case services.ErrInvalidPassword:
			services.CreateLog(&logs.AdminLogs{
				Username:     "",
				ActionType:   utils.ActionLoginAdmin,
				ActionDetail: actionDetail,
				IPAddress:    c.ClientIP(),
				Device:       c.Request.UserAgent(),
				Status:       utils.LogStatusFailed,
			})
			utils.JSONResponse(c, http.StatusUnauthorized, []string{"Invalid password"})
		default:
			services.CreateLog(&logs.AdminLogs{
				Username:     "",
				ActionType:   utils.ActionLoginAdmin,
				ActionDetail: actionDetail,
				IPAddress:    c.ClientIP(),
				Device:       c.Request.UserAgent(),
				Status:       utils.LogStatusFailed,
			})
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Login failed"})
		}
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:     response.ID.String(),
		ActionType:   utils.ActionLoginAdmin,
		ActionDetail: actionDetail,
		IPAddress:    c.ClientIP(),
		Device:       c.Request.UserAgent(),
		Status:       utils.LogStatusSuccess,
	})
	// Respond with user data and token
	utils.JSONResponse(c, http.StatusOK, response)
}

func ValidateByPhone(c *gin.Context) {
	var input struct {
		Phone string `json:"phone" binding:"required"`
	}
	// Bind JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	var result = gin.H{
		"id":           nil,
		"name":         "",
		"birthDay":     "",
		"agentKey":     "",
		"hasConsented": false,
		"status":       true,
		"otp":          true,
	}

	// Find user by phone
	var user users.User
	if err := utils.DB.
		Preload("Role").
		Joins("LEFT JOIN roles ON users.role_id = roles.id").
		Where("users.phone = ? AND LOWER(roles.name) = ?", input.Phone, "user").
		Order("users.updated_at DESC").
		First(&user).Error; err != nil {
		utils.JSONResponse(c, http.StatusOK, result)
		return
	}

	fmt.Println(user.Password)

	result["id"] = user.ID.String()
	result["name"] = user.Name
	result["birthDay"] = user.BirthDay.Format("2006-01-02")
	result["agentKey"] = user.AgentKey
	result["hasConsented"] = user.HasConsented
	result["status"] = user.Status
	result["otp"] = user.Password == ""
	utils.JSONResponse(c, http.StatusOK, result)
}

func RegisterUser(c *gin.Context) {
	var input users.User

	// Bind JSON input first
	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.ID.String(),
			ActionType: utils.ActionRegisterUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Invalid request body",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	// Then validate required fields
	if input.Phone == "" || input.Name == "" {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.ID.String(),
			ActionType: utils.ActionRegisterUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   "phone or name is required",
				"message": "phone or name is required",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"phone or name is required"})
		return
	}

	user, err := services.RegisterUser(&input)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   input.ID.String(),
			ActionType: utils.ActionRegisterUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": input,
				"error":   err.Error(),
				"message": "Failed to register user",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   user.ID.String(),
		ActionType: utils.ActionRegisterUser,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  input,
			"response": user,
			"message":  "User registered successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})

	userResponse := map[string]interface{}{
		"ID":           user.ID,
		"Name":         user.Name,
		"Phone":        user.Phone,
		"BirthDay":     user.BirthDay,
		"HasConsented": user.HasConsented,
		"AgentKey":     user.AgentKey,
	}
	// Respond with success
	utils.JSONResponse(c, http.StatusOK, userResponse)
}

func RegisterAdmin(c *gin.Context) {
	var input users.User

	// Bind JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	// Hash the password
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to hash password"})
		return
	}
	input.Password = hashedPassword
	input.ID = uuid.New()

	// Save the user to the database
	if err := utils.DB.Create(&input).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to register user"})
		return
	}

	// Respond with success
	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "User registered successfully", "data": input})
}

func UpdateUserByID(c *gin.Context) {
	id := c.Param("id")

	var user users.User
	if err := utils.DB.Where("id = ?", id).First(&user).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   id,
			ActionType: utils.ActionUpdateProfile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": id,
				"error":   err.Error(),
				"message": "Invalid phone or password",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusUnauthorized, []string{"Invalid phone or password"})
		return
	}

	var input users.User
	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   id,
			ActionType: utils.ActionUpdateProfile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": id,
				"error":   err.Error(),
				"message": "Failed to bind JSON",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	// Handle password update if provided
	if input.Password != "" {
		// Hash the new password
		hashedPassword, err := utils.HashPassword(input.Password)
		if err != nil {
			services.CreateLog(&logs.AdminLogs{
				Username:   id,
				ActionType: utils.ActionUpdateProfile,
				ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
					"request": id,
					"error":   err.Error(),
					"message": "Failed to hash password",
				}),
				IPAddress: c.ClientIP(),
				Device:    c.Request.UserAgent(),
				Status:    utils.LogStatusFailed,
			})
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to hash password"})
			return
		}
		input.Password = hashedPassword
	}

	// Create a map of fields to update
	updateFields := make(map[string]interface{})
	if input.Name != "" {
		updateFields["Name"] = input.Name
	}
	if input.UserName != "" {
		updateFields["UserName"] = input.UserName
	}
	if input.Password != "" {
		updateFields["Password"] = input.Password
	}
	if input.Phone != "" {
		updateFields["Phone"] = input.Phone
	}
	if !input.BirthDay.IsZero() {
		updateFields["BirthDay"] = input.BirthDay
	}
	if input.Email != "" {
		updateFields["Email"] = input.Email
	}
	if input.Address != "" {
		updateFields["Address"] = input.Address
	}
	if input.ContactName != "" {
		updateFields["ContactName"] = input.ContactName
	}
	if input.ContactNumber != "" {
		updateFields["ContactNumber"] = input.ContactNumber
	}
	if input.Relationship != "" {
		updateFields["Relationship"] = input.Relationship
	}
	if input.CompanyID != nil {
		updateFields["CompanyID"] = input.CompanyID
	}
	if input.ManpowerID != nil {
		updateFields["ManpowerID"] = input.ManpowerID
	}
	if input.AgentKey != nil {
		updateFields["AgentKey"] = input.AgentKey
	}
	if input.HasConsented {
		updateFields["HasConsented"] = true
	}
	if input.AdvisorName != nil {
		updateFields["AdvisorName"] = input.AdvisorName
	}
	if input.AdvisorNumber != nil {
		updateFields["AdvisorNumber"] = input.AdvisorNumber
	}
	if input.AdvisorPayment != nil {
		updateFields["AdvisorPayment"] = input.AdvisorPayment
	} else {
		updateFields["AdvisorPayment"] = false
	}

	// Update user with the specified fields
	if err := utils.DB.Model(&user).Updates(updateFields).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   id,
			ActionType: utils.ActionUpdateProfile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": id,
				"error":   err.Error(),
				"message": "Failed to update user",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to update user"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   id,
		ActionType: utils.ActionUpdateProfile,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  id,
			"response": user,
			"message":  "User updated successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	// ตอบกลับด้วยข้อมูลที่อัปเดตแล้ว
	utils.JSONResponse(c, http.StatusOK, gin.H{"message": "User updated successfully", "data": user})
}

func UpdateUserAdmin(c *gin.Context) {
	// Get user ID from URL parameter
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid user ID format"})
		return
	}

	// Bind JSON input to a map to allow flexible updates
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	// Process role_id if provided
	if roleIDStr, ok := input["role_id"].(string); ok {
		roleID, err := uuid.Parse(roleIDStr)
		if err != nil {
			utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid role ID format"})
			return
		}
		input["role_id"] = roleID
	}

	// Call service function to update the admin user
	updatedUser, err := services.UpdateUserAdmin(userID, input)
	if err != nil {
		switch err {
		case services.ErrUserNotFound:
			utils.JSONResponse(c, http.StatusNotFound, []string{"Admin user not found"})
		default:
			utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		}
		return
	}

	// Return the updated user data directly (same format as login/admin)
	utils.JSONResponse(c, http.StatusOK, updatedUser)
}

func ChangeUserPassword(c *gin.Context) {
	// Get user ID from URL parameter
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid user ID format"})
		return
	}

	// Bind JSON input
	var input struct {
		OldPassword string `json:"oldPassword" binding:"required"`
		NewPassword string `json:"newPassword" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{err.Error()})
		return
	}

	// Call service function to change the password
	err = services.ChangeUserPassword(userID, input.OldPassword, input.NewPassword)
	if err != nil {
		switch err {
		case services.ErrUserNotFound:
			utils.JSONResponse(c, http.StatusNotFound, []string{"User not found"})
		case services.ErrOldPasswordIncorrect:
			utils.JSONResponse(c, http.StatusUnauthorized, []string{"Old password is incorrect"})
		default:
			utils.JSONResponse(c, http.StatusInternalServerError, []string{err.Error()})
		}
		return
	}

	// Return success message
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Password changed successfully",
	})
}

func GetUsers(c *gin.Context) {
	// Get query parameters for pagination
	limitParam := c.DefaultQuery("limit", "10")
	offsetParam := c.DefaultQuery("offset", "0")
	sortBy := c.DefaultQuery("sortBy", "name")
	sortOrder := c.DefaultQuery("sortOrder", "asc")
	roleFilter := c.Query("role")
	searchQuery := c.Query("search")
	statusFilter := c.Query("status")
	typeParam := c.Query("type")

	// Parse pagination parameters
	limit, err := strconv.Atoi(limitParam)
	if err != nil || limit <= 0 {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid limit value"})
		return
	}

	offset, err := strconv.Atoi(offsetParam)
	if err != nil || offset < 0 {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid offset value"})
		return
	}

	// Build the query
	query := utils.DB.Model(&users.User{}).Preload("Role")

	// Custom logic for type param (user or not user)
	if typeParam == "admin" {
		// Only role name = 'user'
		query = query.Joins("JOIN roles ON roles.id = users.role_id AND roles.name not in ('user', 'supperAdmin')")
	} else if typeParam == "user" {
		// Any type that is not 'user' (if type param exists and is not 'user')
		query = query.Joins("JOIN roles ON roles.id = users.role_id AND roles.name = ?", "user")
	} else if typeParam == "modulator" {
		// Any type that is not 'user' (if type param exists and is not 'user')
		query = query.Joins("JOIN roles ON roles.id = users.role_id AND roles.name not in ('user', 'admin','supperAdmin')")
	}

	// Apply filters
	if roleFilter != "" {
		// Check if the role filter is a UUID (role ID) or a string (role name)
		roleID, err := uuid.Parse(roleFilter)
		if err == nil {
			// If role filter is a valid UUID, filter by role ID
			query = query.Where("users.role_id = ?", roleID)
		} else {
			// If role filter is not a valid UUID, assume it's a role name
			query = query.Joins("JOIN roles ON roles.id = users.role_id AND roles.name = ?", roleFilter)
		}
	}

	if statusFilter != "" {
		statusValue := statusFilter == "true" || statusFilter == "1"
		query = query.Where("users.status = ?", statusValue)
	}

	if searchQuery != "" {
		// Search in name, phone, email, and username
		searchPattern := "%" + searchQuery + "%"
		query = query.Where(
			"users.name LIKE ? OR users.phone LIKE ? OR users.email LIKE ? OR users.user_name LIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern,
		)
	}

	// Count total records (for pagination)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to count users"})
		return
	}

	// Apply sorting
	switch sortBy {
	case "name":
		query = query.Order("users.name " + sortOrder)
	case "email":
		query = query.Order("users.email " + sortOrder)
	case "phone":
		query = query.Order("users.phone " + sortOrder)
	case "status":
		query = query.Order("users.status " + sortOrder)
	case "role":
		query = query.Joins("JOIN roles ON roles.id = users.role_id").Order("roles.name " + sortOrder)
	default:
		query = query.Order("users.name ASC")
	}

	// Apply pagination
	query = query.Limit(limit).Offset(offset)

	// Execute query
	var usersList []users.User
	if err := query.Find(&usersList).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve users"})
		return
	}

	// Format the response
	formattedUsers := make([]map[string]interface{}, 0, len(usersList))
	for _, user := range usersList {
		formattedUsers = append(formattedUsers, map[string]interface{}{
			"id":            user.ID,
			"companyId":     user.CompanyID,
			"manpowerId":    user.ManpowerID,
			"name":          user.Name,
			"userName":      user.UserName,
			"phone":         user.Phone,
			"email":         user.Email,
			"address":       user.Address,
			"birthDay":      user.BirthDay,
			"contactName":   user.ContactName,
			"contactNumber": user.ContactNumber,
			"relationship":  user.Relationship,
			"status":        user.Status,
			"role": map[string]interface{}{
				"id":   user.RoleID,
				"name": user.Role.Name,
			},
		})
	}

	// Return response with pagination metadata
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"users":  formattedUsers,
	})
}

func DeleteUsers(c *gin.Context) {
	// Get user ID from URL parameter
	userIDStr := c.Param("id")
	if userIDStr == "" {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"User ID is required"})
		return
	}

	// Parse user ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid user ID format"})
		return
	}

	// Start a transaction
	tx := utils.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Check if user is an admin (can't be deleted)
	var user users.User
	if err := tx.Joins("JOIN roles ON roles.id = users.role_id").Where("users.id = ?", userID).First(&user).Error; err != nil {
		tx.Rollback()
		if err == gorm.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"User not found"})
		} else {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to check user"})
		}
		return
	}

	// Check if user is an admin
	var role users.Role
	if err := tx.First(&role, user.RoleID).Error; err != nil {
		tx.Rollback()
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to check user role"})
		return
	}

	// If user is an admin, don't allow deletion
	// if role.Name == "admin" {
	// 	tx.Rollback()
	// 	utils.JSONResponse(c, http.StatusForbidden, gin.H{
	// 		"message": "Cannot delete admin users",
	// 	})
	// 	return
	// }

	// Delete notifications associated with this user
	if err := tx.Where("user_id = ?", userID).Delete(&notificationPackage.NotificationModel{}).Error; err != nil {
		tx.Rollback()
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete user notifications"})
		return
	}

	// Delete map user job records
	if err := tx.Where("user_id = ?", userID).Delete(&users.MapUserJob{}).Error; err != nil {
		tx.Rollback()
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete user job mappings"})
		return
	}

	// Delete the user
	result := tx.Where("id = ?", userID).Delete(&users.User{})
	if result.Error != nil {
		tx.Rollback()
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to delete users"})
		return
	}

	// Commit the transaction
	if err := tx.Commit().Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to commit transaction"})
		return
	}

	// Return success message
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message":   "User deleted successfully",
		"deletedID": userID,
	})
}

func GetUserByID(c *gin.Context) {
	// Get user ID from URL parameter
	userIDStr := c.Param("id")
	if userIDStr == "" {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"User ID is required"})
		return
	}

	// Parse user ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid user ID format"})
		return
	}

	// Query the database for the user with preloaded role
	var user users.User
	if err := utils.DB.Preload("Role").First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.JSONResponse(c, http.StatusNotFound, []string{"User not found"})
		} else {
			utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to retrieve user"})
		}
		return
	}

	// Format the response
	formattedUser := map[string]interface{}{
		"id":            user.ID,
		"companyId":     user.CompanyID,
		"manpowerId":    user.ManpowerID,
		"agentKey":      user.AgentKey,
		"name":          user.Name,
		"userName":      user.UserName,
		"phone":         user.Phone,
		"email":         user.Email,
		"address":       user.Address,
		"birthDay":      user.BirthDay,
		"contactName":   user.ContactName,
		"contactNumber": user.ContactNumber,
		"relationship":  user.Relationship,
		"status":        user.Status,
		"role": map[string]interface{}{
			"id":   user.RoleID,
			"name": user.Role.Name,
		},
	}

	// Return the user data
	utils.JSONResponse(c, http.StatusOK, formattedUser)
}

func GetUserAdvisorList(c *gin.Context) {
	// Get the advisor's phone number from query parameter
	advisorNumber := c.Query("advisor")
	if advisorNumber == "" {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionGetUserAdvisorList,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": advisorNumber,
				"error":   "advisor query parameter is required",
				"message": "Failed to retrieve advisor list",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"advisor query parameter is required"})
		return
	}

	// Define a struct to hold the query result
	type AdvisorInfo struct {
		Name           string `json:"name"`
		Phone          string `json:"phone"`
		AdvisorPayment *bool  `json:"advisor_payment"`
	}

	var advisors []AdvisorInfo

	// Execute the raw SQL query
	query := "SELECT u.name, u.phone, u.advisor_payment FROM users u WHERE u.advisor_number = ?"
	if err := utils.DB.Raw(query, advisorNumber).Scan(&advisors).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionGetUserAdvisorList,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": advisorNumber,
				"error":   "Failed to fetch advisor list",
				"message": "Failed to fetch advisor list",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to fetch advisor list"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   "",
		ActionType: utils.ActionGetUserAdvisorList,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  advisorNumber,
			"response": advisors,
			"message":  "Advisor list retrieved successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	// Ensure advisors is [] instead of nil
	if advisors == nil {
		advisors = []AdvisorInfo{}
	}
	// Return the list of advisors
	utils.JSONResponse(c, http.StatusOK, advisors)
}

func SelectUsersAgentStaff(c *gin.Context) {
	var result []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Role     string `json:"role"`
		AgentKey string `json:"agentKey"`
		Phone    string `json:"phone"`
	}

	if err := utils.DB.Table("users u").
		Select("u.id, u.name, r.name as role, u.agent_key, u.phone").
		Joins("left join roles r on r.id = u.role_id").
		Where("r.name IN ?", []string{"agent"}).
		Scan(&result).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to fetch users"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, result)
}

func SelectUsers(c *gin.Context) {
	var result []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Role     string `json:"role"`
		AgentKey string `json:"agentKey"`
	}

	if err := utils.DB.Table("users u").
		Select("u.id, u.name, r.name as role, u.agent_key").
		Joins("left join roles r on r.id = u.role_id").
		Scan(&result).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to fetch users"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, result)
}

func GetResetPassword(c *gin.Context) {
	// Get phone number from query parameter
	phone := c.Query("phone")
	if phone == "" {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionForgotPassword,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": phone,
				"error":   "Phone number is required",
				"message": "Failed to retrieve profile",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{
			"error": "Phone number is required",
		})
		return
	}

	// Call service to get user details
	userID, err := services.GetResetPassword(phone)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionForgotPassword,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": phone,
				"error":   err.Error(),
				"message": "Failed to retrieve profile",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userID.String(),
		ActionType: utils.ActionForgotPassword,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": phone,
			"response": gin.H{
				"userID": userID,
			},
			"message": "Failed to retrieve profile",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	// Return user details (name and birth date)
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"userID": userID,
	})
}

func GetResetPasswordAdmin(c *gin.Context) {
	// Get phone number from query parameter
	phone := c.Query("phone")
	userName := c.Query("userName")

	if phone == "" || userName == "" {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionForgotPassword,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": phone,
				"error":   "Phone number is required",
				"message": "Failed to retrieve profile",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, gin.H{
			"error": "Phone number is required or userName is required",
		})
		return
	}

	// Call service to get user details
	userID, err := services.GetResetPasswordAdmin(phone, userName)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionForgotPassword,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": phone,
				"error":   err.Error(),
				"message": "Failed to retrieve profile",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userID.String(),
		ActionType: utils.ActionForgotPassword,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": phone,
			"response": gin.H{
				"userID": userID,
			},
			"message": "Failed to retrieve profile",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	// Return user details (name and birth date)
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"userID": userID,
	})
}

func ResetPassword(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID.String(),
			ActionType: utils.ActionResetPassword,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idStr,
				"error":   err.Error(),
				"message": "Invalid user ID format",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid user ID format"})
		return
	}

	// Bind JSON input
	var input struct {
		Password string `json:"password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID.String(),
			ActionType: utils.ActionResetPassword,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idStr,
				"error":   err.Error(),
				"message": "Invalid input format",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid input format"})
		return
	}

	// Call service to get user details
	err = services.ResetPassword(userID, input.Password)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userID.String(),
			ActionType: utils.ActionResetPassword,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idStr,
				"error":   err.Error(),
				"message": "Invalid input format",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userID.String(),
		ActionType: utils.ActionResetPassword,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request":  idStr,
			"response": "Password reset successfully",
			"message":  "Password reset successfully",
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	// Return user details (name and birth date)
	utils.JSONResponse(c, http.StatusOK, gin.H{
		"message": "Password reset successfully",
	})
}

func GetProfile(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   "",
			ActionType: utils.ActionGetProfile,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idStr,
				"error":   err.Error(),
				"message": "Invalid user ID format",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid user ID format"})
		return
	}

	// Find user by phone
	var userEntity users.User
	if err := utils.DB.Preload("Role").Where("id = ? AND status = true", userID).First(&userEntity).Error; err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   userEntity.ID.String(),
			ActionType: utils.ActionLoginUser,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": idStr,
				"error":   err.Error(),
				"message": "Invalid user ID format",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusBadRequest, []string{"Invalid phone or password"})
		return
	}

	// Map the userEntity to LoginUserResponse:
	response := models.LoginUserResponse{
		ID:             userEntity.ID,
		Name:           userEntity.Name,
		Phone:          userEntity.Phone,
		BirthDay:       userEntity.BirthDay,
		ContactName:    userEntity.ContactName,
		ContactNumber:  userEntity.ContactNumber,
		Relationship:   userEntity.Relationship,
		Status:         userEntity.Status,
		AdvisorName:    derefString(userEntity.AdvisorName),
		AdvisorNumber:  derefString(userEntity.AdvisorNumber),
		AdvisorPayment: boolToString(userEntity.AdvisorPayment),
		Role: models.RoleSimple{
			Name: userEntity.Role.Name,
		},
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   userEntity.ID.String(),
		ActionType: utils.ActionLoginUser,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": idStr,
			"message": "Success",
			"data":    response,
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	// Respond with user data and token
	utils.JSONResponse(c, http.StatusOK, response)
}

func GetUsersAgentStaff(c *gin.Context) {
	var users []users.User

	// Query to get users with role 'agent' or 'staff'
	if err := utils.DB.Where("role_id IN (SELECT id FROM roles WHERE name IN ('agent', 'staff'))").
		Select("id, name, phone, role_id").
		Find(&users).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to fetch users"})
		return
	}

	utils.JSONResponse(c, http.StatusOK, users)
}

// GetAdvisorUsers returns a paginated list of users with their advisor information
func GetAdvisorUsers(c *gin.Context) {
	// Get pagination parameters
	idStr := c.Query("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	// Call service to get advisor users
	response, err := services.GetAdvisorUsers(page, limit, search)
	if err != nil {
		services.CreateLog(&logs.AdminLogs{
			Username:   idStr,
			ActionType: utils.ActionGetAdvisorUsers,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": utils.BuildLogJSONAny(map[string]interface{}{
					"page":   page,
					"limit":  limit,
					"search": search,
				}),
				"error":   err.Error(),
				"message": "Failed to fetch advisor users",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})

		services.CreateLog(&logs.AdminLogs{
			Username:   idStr,
			ActionType: utils.ActionGetAdvisorUsers,
			ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
				"request": utils.BuildLogJSONAny(map[string]interface{}{
					"page":   page,
					"limit":  limit,
					"search": search,
				}),
				"message": "Failed to fetch advisor users",
			}),
			IPAddress: c.ClientIP(),
			Device:    c.Request.UserAgent(),
			Status:    utils.LogStatusFailed,
		})
		utils.JSONResponse(c, http.StatusInternalServerError, []string{"Failed to fetch advisor users"})
		return
	}

	services.CreateLog(&logs.AdminLogs{
		Username:   idStr,
		ActionType: utils.ActionGetAdvisorUsers,
		ActionDetail: utils.BuildLogJSONAny(map[string]interface{}{
			"request": utils.BuildLogJSONAny(map[string]interface{}{
				"page":   page,
				"limit":  limit,
				"search": search,
			}),
			"message": "Success",
			"data":    response,
		}),
		IPAddress: c.ClientIP(),
		Device:    c.Request.UserAgent(),
		Status:    utils.LogStatusSuccess,
	})
	utils.JSONResponse(c, http.StatusOK, response)
}
