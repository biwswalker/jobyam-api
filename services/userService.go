package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	notificationPackage "job-connect-api/entity/notificationPackage"
	"job-connect-api/entity/users"
	"job-connect-api/models"
	"job-connect-api/utils"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrInvalidUser        = errors.New("invalid user")
	ErrInvalidCredentials = errors.New("invalid phone or password")
)

// boolToString converts a *bool to string ("true"/"false"), returns empty string if nil
func boolToString(b *bool) string {
	if b == nil {
		return ""
	}
	return fmt.Sprintf("%t", *b)
}

// derefString returns the string value or empty string if nil
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// LoginUser handles user login with phone and password
func LoginUser(phone, password string) (*models.LoginUserResponse, error) {
	var userEntity users.User

	// Find user by phone
	err := utils.DB.
		Preload("Role").
		Joins("LEFT JOIN roles ON users.role_id = roles.id").
		Where("users.phone = ? AND users.status = true AND LOWER(roles.name) = ?",
			phone, "user").
		First(&userEntity).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("database error: %v", err)
	}

	// Verify password
	if !utils.CheckPasswordHash(password, userEntity.Password) {
		return nil, ErrInvalidCredentials
	}

	// Get user notifications
	notifications, err := GetUserNotifications(userEntity.ID, 10000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get user notifications: %v", err)
	}

	// Map to response
	response := &models.LoginUserResponse{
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
		Notifications:  notifications,
	}

	if userEntity.Role.ID != uuid.Nil {
		response.Role = models.RoleSimple{
			Name: userEntity.Role.Name,
		}
	}

	return response, nil
}

// GetUserNotifications retrieves notifications for a user
func GetUserNotifications(userID uuid.UUID, limit, offset int) ([]models.NotificationsResponse, error) {
	// Retrieve total count of notifications for the user
	var notifications []notificationPackage.NotificationModel
	if err := utils.DB.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error; err != nil {
		return nil, err
	}

	// Map to response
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

	return notificationsResponse, nil
}

func LoginUserAdmin(userName string, password string) (*models.LoginUserAdminResponse, error) {
	// Use a single optimized query to find user with role
	// Select only the fields we need to improve performance
	var user users.User

	// Use a more efficient query with specific field selection
	query := utils.DB.Table("users").
		Select("users.id, users.company_id, users.manpower_id, users.agent_key, users.name, users.phone, users.birth_day, users.email, users.address, users.contact_name, users.contact_number, users.status, users.password, users.role_id, roles.name as role_name").
		Joins("JOIN roles ON roles.id = users.role_id AND roles.name <> 'user'").
		Where("users.user_name = ? and users.status = true", userName)

	// Execute the query
	rows, err := query.Rows()
	if err != nil {
		return nil, ErrInvalidUser
	}
	defer rows.Close()

	// Check if we have a result
	if !rows.Next() {
		return nil, ErrInvalidUser
	}

	// Scan the result
	var roleName string
	if err := rows.Scan(
		&user.ID,
		&user.CompanyID,
		&user.ManpowerID,
		&user.AgentKey,
		&user.Name,
		&user.Phone,
		&user.BirthDay,
		&user.Email,
		&user.Address,
		&user.ContactName,
		&user.ContactNumber,
		&user.Status,
		&user.Password,
		&user.RoleID,
		&roleName,
	); err != nil {
		return nil, fmt.Errorf("error scanning user data: %w", err)
	}

	// Check password - this must be done in application code
	if !utils.CheckPasswordHash(password, user.Password) {
		return nil, ErrInvalidPassword
	}

	// Create response
	response := &models.LoginUserAdminResponse{
		ID:            user.ID,
		CompanyID:     derefString(user.CompanyID),
		ManpowerID:    derefString(user.ManpowerID),
		AgentKey:      derefString(user.AgentKey),
		Name:          user.Name,
		Phone:         user.Phone,
		BirthDay:      user.BirthDay,
		Email:         user.Email,
		Address:       user.Address,
		ContactName:   user.ContactName,
		ContactNumber: user.ContactNumber,
		Status:        user.Status,
		Role: models.RoleSimple{
			Name: roleName,
			// Permissions: permissionNames,
		},
	}

	return response, nil
}

func RegisterUser(input *users.User) (*users.User, error) {
	var existingUser users.User

	// Check if user with phone exists
	result := utils.DB.Where("id = ?", input.ID).First(&existingUser)
	if result.Error == nil {
		// User exists, update fields
		updates := map[string]interface{}{
			"name":          input.Name,
			"birth_day":     input.BirthDay,
			"has_consented": input.HasConsented,
			"agent_key":     input.AgentKey,
			"created_at":    time.Now(),
			"created_by":    "user",
			"updated_at":    time.Now(),
			"updated_by":    "user",
			"status":        true,
			// Add any other fields that should be updated
		}

		if err := utils.DB.Model(&existingUser).Updates(updates).Error; err != nil {
			return nil, err
		}
		return &existingUser, nil
	} else if result.Error != gorm.ErrRecordNotFound {
		// Database error occurred
		return nil, result.Error
	}

	var role users.Role
	if err := utils.DB.Where("UPPER(name) = ?", "USER").First(&role).Error; err != nil {
		return nil, errors.New("failed to find default role")
	}

	// Set required fields for new user
	input.ID = uuid.New()
	input.RoleID = role.ID
	input.Status = true
	// Create new user
	if err := utils.DB.Create(input).Error; err != nil {
		return nil, err
	}

	return input, nil
}

func UpdateUserAdmin(userID uuid.UUID, updates map[string]interface{}) (*models.LoginUserAdminResponse, error) {
	// Find the user by ID
	var user users.User
	if err := utils.DB.Joins("JOIN roles ON roles.id = users.role_id AND roles.name <> 'user'").Where("users.id = ?", userID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("error finding admin user: %w", err)
	}
	fmt.Println("updates1:", updates)

	// Handle field mappings from JSON to database columns (only fields that need renaming)
	fieldMappings := map[string]string{
		"birthDay":      "birth_day",
		"agentKey":      "agent_key",
		"contactName":   "contact_name",
		"contactNumber": "contact_number",
		"manpowerId":    "manpower_id",
		"userName":      "user_name",
	}

	// Process field mappings for fields that need renaming
	for jsonField, dbField := range fieldMappings {
		if value, ok := updates[jsonField]; ok {
			updates[dbField] = value
			delete(updates, jsonField)
		}
	}

	// Handle role_id separately to ensure it's preserved
	if roleID, ok := updates["role_id"]; ok {
		updates["role_id"] = roleID
	}

	// Handle password update if provided
	if password, ok := updates["password"].(string); ok && password != "" {
		hashedPassword, err := utils.HashPassword(password)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		updates["password"] = hashedPassword
	} else {
		delete(updates, "password")
	}

	fmt.Println("updates", updates)
	// Update the user
	if err := utils.DB.Model(&user).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to update admin user: %w", err)
	}

	// Reload the user with role to get the updated data
	if err := utils.DB.Preload("Role").Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, fmt.Errorf("error reloading user data: %w", err)
	}

	// Get permissions for the user's role
	var permissionNames []string
	if err := utils.DB.Raw("SELECT p.name FROM permissions p "+
		"JOIN role_permissions rp ON rp.permission_id = p.id "+
		"WHERE rp.role_id = ? AND p.active = true", user.RoleID).Pluck("name", &permissionNames).Error; err != nil {
		// Log the error but continue - permissions will be empty
		fmt.Printf("Failed to retrieve permissions: %v\n", err)
		// Initialize empty array to avoid nil
		permissionNames = []string{}
	}

	// Create response in the same format as LoginUserAdmin
	response := &models.LoginUserAdminResponse{
		ID:            user.ID,
		AgentKey:      derefString(user.AgentKey),
		CompanyID:     derefString(user.CompanyID),
		ManpowerID:    derefString(user.ManpowerID),
		Name:          user.Name,
		Phone:         user.Phone,
		BirthDay:      user.BirthDay,
		Email:         user.Email,
		Address:       user.Address,
		ContactName:   user.ContactName,
		ContactNumber: user.ContactNumber,
		Relationship:  user.Relationship,
		Status:        user.Status,
		Role: models.RoleSimple{
			Name:        user.Role.Name,
			Permissions: permissionNames,
		},
	}

	return response, nil
}

var ErrOldPasswordIncorrect = errors.New("old password is incorrect")

func GetAdvisorUsers(page, limit int, search string) (*models.AdvisorUserListResponse, error) {
	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 10000 {
		limit = 10
	}
	offset := (page - 1) * limit

	// Base query
	query := utils.DB.Table("users u").
		Select(`
		u.id,
		a."name",
		u.phone, 
		u.birth_day,
		u.contact_name,
		u.contact_number,
		u.relationship,
		u.advisor_name,
		u.advisor_number,
		u.advisor_payment`).
		Joins("INNER JOIN users a ON u.advisor_number = a.phone").
		Where("u.advisor_number IS NOT NULL AND u.advisor_number <> ''")

	// Apply search filter if provided
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where(
			"u.name ILIKE ? OR u.phone ILIKE ? OR a.name ILIKE ? OR u.advisor_number ILIKE ?",
			searchPattern, searchPattern, searchPattern, searchPattern,
		)
	}

	// Get total count for pagination
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// Calculate total pages
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	// Apply pagination
	var results []map[string]interface{}
	if err := query.Offset(offset).Limit(limit).Find(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch users: %w", err)
	}

	// Convert results to AdvisorUser slice
	var advisorUsers []models.AdvisorUser
	for _, r := range results {
		var advisorPayment *bool
		if ap, ok := r["advisor_payment"].(bool); ok {
			advisorPayment = &ap
		}
		advisorUser := models.AdvisorUser{
			ID:             fmt.Sprint(r["id"]),
			Name:           fmt.Sprint(r["name"]),
			Phone:          fmt.Sprint(r["phone"]),
			ContactName:    fmt.Sprint(r["contact_name"]),
			ContactNumber:  fmt.Sprint(r["contact_number"]),
			Relationship:   fmt.Sprint(r["relationship"]),
			AdvisorName:    fmt.Sprint(r["advisor_name"]),
			AdvisorNumber:  fmt.Sprint(r["advisor_number"]),
			AdvisorPayment: advisorPayment,
		}
		if birthDay, ok := r["birth_day"].(time.Time); ok {
			advisorUser.BirthDay = birthDay
		}
		advisorUsers = append(advisorUsers, advisorUser)
	}

	// Prepare response
	response := &models.AdvisorUserListResponse{
		Data: advisorUsers,
		Pagination: models.AdvisorUserPagination{
			CurrentPage: page,
			TotalPages:  totalPages,
			TotalItems:  int(total),
			PerPage:     limit,
		},
	}

	// Add search term to response if provided
	if search != "" {
		response.Search = search
	}

	return response, nil
}

func ChangeUserPassword(userID uuid.UUID, oldPassword, newPassword string) error {
	// Find the user by ID
	var user users.User
	if err := utils.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrUserNotFound
		}
		return fmt.Errorf("error finding user: %w", err)
	}

	// Verify the old password
	if !utils.CheckPasswordHash(oldPassword, user.Password) {
		return ErrOldPasswordIncorrect
	}

	// Hash the new password
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// Update the user's password
	if err := utils.DB.Model(&user).Update("password", hashedPassword).Error; err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

func GetResetPassword(phone string) (uuid.UUID, error) {
	// Find active user by phone number with role 'user'
	var user users.User
	err := utils.DB.
		Select("users.id").
		Joins("LEFT JOIN roles ON users.role_id = roles.id").
		Where("users.phone = ? AND LOWER(roles.name) = ? AND users.status = true", phone, "user").
		First(&user).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return uuid.Nil, fmt.Errorf("user not found with phone: %s", phone)
		}
		return uuid.Nil, fmt.Errorf("error finding user: %v", err)
	}

	return user.ID, nil
}

func GetResetPasswordAdmin(phone string, userName string) (uuid.UUID, error) {
	// Find active user by phone number with role 'user'
	var user users.User
	err := utils.DB.
		Select("users.id").
		Where("users.phone = ? AND users.user_name = ?", phone, userName).
		First(&user).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return uuid.Nil, fmt.Errorf("user not found with phone: %s and user_name: %s", phone, userName)
		}
		return uuid.Nil, fmt.Errorf("error finding user: %v", err)
	}

	return user.ID, nil
}

func ResetPassword(userID uuid.UUID, password string) error {
	var user users.User

	// Find user by phone number
	if err := utils.DB.Select("id").Where("id = ?", userID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("user not found with phone: %s", userID)
		}
		return fmt.Errorf("error finding user: %v", err)
	}

	// Hash the new password
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %v", err)
	}

	// Update the user's password in the database
	if err := utils.DB.Model(&user).Update("password", hashedPassword).Error; err != nil {
		return fmt.Errorf("failed to update password: %v", err)
	}

	// Return the new temporary password (in a real app, you might want to send this via email/SMS)
	return nil
}

func UpdateAdvisorPayment(userID uuid.UUID, payment bool) error {
	// Find the user by ID
	var user users.User
	if err := utils.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrUserNotFound
		}
		return fmt.Errorf("error finding user: %w", err)
	}

	// Update the user's advisor payment
	if err := utils.DB.Model(&user).Update("advisor_payment", payment).Error; err != nil {
		return fmt.Errorf("failed to update advisor payment: %w", err)
	}

	return nil
}
