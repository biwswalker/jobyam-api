package utils

import (
	"log/slog"
	"os"
)

var Logger *slog.Logger

func init() {
	// Initialize the logger with JSON handler for structured logging
	Logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}

const (
	LogStatusSuccess    = "Success"
	LogStatusFailed     = "Failed"
	LogStatusProcessing = "Processing"
	LogStatusEarlyHints = "Early Hints"
	LogWarning          = "Warning"
	LogInfo             = "Info"
	LogDebug            = "Debug"
	LogError            = "Error"

	ActionLoginUser          = "Login User"
	ActionSearch             = "Job Search"
	ActionJobPosting         = "Job Posting Pages"
	ActionInsertMapUserJob   = "Interested Job"
	ActionDeleteMapUserJob   = "Cancel Interested Job"
	ActionUpdateAssigned     = "Update Assigned"
	ActionGetUserAdvisorList = "Get User Advisor List"
	ActionGetUserPlanMaster  = "Get User Plan Master"
	ActionCreatePlanMaster   = "Create Plan Master"
	ActionNotify             = "Notify"
	ActionUpdateProfile      = "Update Profile"
	ActionUploadAttractFile  = "Upload Attract File"
	ActionDeleteAttractFile  = "Delete Attract File"
	ActionRegisterUser       = "Register User"
	ActionGetProfile         = "Get Profile"

	ActionLoginAdmin         = "Login Admin"
	ActionForgotPassword     = "Forgot Password"
	ActionResetPassword      = "Reset Password"
	ActionGetDashboard       = "Dashboard"
	ActionGetNotification    = "Notification Page"
	ActionGetMapUserJob      = "Applicants List Page"
	ActionCreateNotification = "Send Notification To User"
	ActionReadNotification   = "Read Notification"
	ActionTotalJob           = "Total Jobs Page"
	ActionDelayedJob         = "Delayed Jobs Page"
	ActionSuccessJob         = "Successful Jobs Page"
	ActionCancelMapUserJob   = "Cancel Interested Job"
	ActionApplicantDetails   = "Applicant Details Pages"
	ActionCreateJob          = "Create Job"
	ActionDeleteJob          = "Delete Job"
	ActionUpdateJob          = "Update Job"
	ActionGetAdvisorUsers    = "Job Referral List Page"
	ActionUpdatePayment      = "Update Payment"
)

// actionTypeMap maps action type constants to their values
var actionTypeMap = map[string]string{
	"ActionLoginUser":          ActionLoginUser,
	"ActionSearch":             ActionSearch,
	"ActionJobPosting":         ActionJobPosting,
	"ActionInsertMapUserJob":   ActionInsertMapUserJob,
	"ActionDeleteMapUserJob":   ActionDeleteMapUserJob,
	"ActionUpdateAssigned":     ActionUpdateAssigned,
	"ActionGetUserAdvisorList": ActionGetUserAdvisorList,
	"ActionGetUserPlanMaster":  ActionGetUserPlanMaster,
	"ActionCreatePlanMaster":   ActionCreatePlanMaster,
	"ActionNotify":             ActionNotify,
	"ActionUpdateProfile":      ActionUpdateProfile,
	"ActionUploadAttractFile":  ActionUploadAttractFile,
	"ActionDeleteAttractFile":  ActionDeleteAttractFile,
	"ActionRegisterUser":       ActionRegisterUser,
	"ActionGetProfile":         ActionGetProfile,

	"ActionLoginAdmin":         ActionLoginAdmin,
	"ActionForgotPassword":     ActionForgotPassword,
	"ActionResetPassword":      ActionResetPassword,
	"ActionGetDashboard":       ActionGetDashboard,
	"ActionGetNotification":    ActionGetNotification,
	"ActionGetMapUserJob":      ActionGetMapUserJob,
	"ActionCreateNotification": ActionCreateNotification,
	"ActionReadNotification":   ActionReadNotification,
	"ActionTotalJob":           ActionTotalJob,
	"ActionDelayedJob":         ActionDelayedJob,
	"ActionSuccessJob":         ActionSuccessJob,
	"ActionCancelMapUserJob":   ActionCancelMapUserJob,
	"ActionApplicantDetails":   ActionApplicantDetails,
	"ActionCreateJob":          ActionCreateJob,
	"ActionDeleteJob":          ActionDeleteJob,
	"ActionUpdateJob":          ActionUpdateJob,
	"ActionGetAdvisorUsers":    ActionGetAdvisorUsers,
	"ActionUpdatePayment":      ActionUpdatePayment,
}

func GetActionTypeValue(actionType string) string {
	if value, exists := actionTypeMap[actionType]; exists {
		return value
	}
	return actionType
}
