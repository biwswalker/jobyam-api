package routes

import (
	"net/http"
	"time"

	"job-connect-api/controllers"
	"job-connect-api/services"
	"job-connect-api/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(hub *services.Hub) *gin.Engine {
	r := gin.New()
	r.RedirectTrailingSlash = false // Disable automatic trailing slash redirection

	// Enable CORS with custom configuration
	config := cors.Config{
		// AllowOrigins:     []string{"http://example.com", "http://localhost:5173"}, // Allow specific origins
		AllowOrigins:     []string{"*"},                                       // Allow specific origins
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},            // Allow specific methods
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"}, // Allow specific headers
		ExposeHeaders:    []string{"Content-Length"},                          // Expose specific headers
		AllowCredentials: true,                                                // Allow credentials
		MaxAge:           12 * time.Hour,                                      // Set max age for preflight requests
	}

	r.Use(cors.New(config))

	// Connect to the database
	utils.ConnectDatabase()
	r.Static("/uploads", "./uploads")

	r.GET("/ws", func(c *gin.Context) {
		services.NewWebSocketHandler(hub)(c.Writer, c.Request)
	})

	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "API JOBYAM...")
	})

	// 2) Notify endpoint ทดสอบส่งข้อความไป user
	r.GET("/notify", func(c *gin.Context) {
		userID := c.Query("user_id")
		message := c.Query("message")
		if userID == "" || message == "" {
			c.String(http.StatusBadRequest, "Missing user_id or message")
			return
		}
		hub.SendMessageToUser(userID, message)
		c.String(http.StatusOK, "Sent\n")
	})

	job := r.Group("/jobs") // Create a job group
	{
		job.GET("", controllers.SearchJobs)
		job.GET(":id", controllers.GetJobByIDController)
		job.GET("/company/select", controllers.SelectCompany) // New company select
		job.GET("/company", controllers.GetCompany)
		job.GET("/companyById/:id", controllers.GetCompanyByID)
		job.GET("/types", controllers.GetJobsType)
		job.GET("/types/select", controllers.SelectJobsType) // New company select
		job.GET("/search", controllers.SearchJobs)
		job.GET("/score", controllers.GetScore)
		job.GET("/isLike", controllers.GetIsLike)

		job.POST("", controllers.CreateJob) // Create a new job
		job.POST("/types", controllers.CreateJobsType)
		job.POST("/company", controllers.CreateCompany)
		job.POST("/create/image/:jobID", controllers.CreateJobImage)
		job.POST("/create/video/:jobID", controllers.CreateJobVideo)
		job.POST("/create/title/:id", controllers.UpdateJobTitleMedia)

		job.PUT(":id", controllers.UpdateJob)
		job.PUT("/update/status/:id", controllers.UpdateJobStatus)
		job.PUT("/types/:id", controllers.UpdateJobTypes)
		job.PUT("/company/:id", controllers.UpdateCompany)

		job.DELETE("/:id", controllers.DeleteJob)
		job.DELETE("/company/:id", controllers.DeleteCompany)
		job.DELETE("/types/:id", controllers.DeleteJobTypes)
		job.DELETE("/delete/image/:id", controllers.DeleteJobImage)
		job.DELETE("/delete/video/:id", controllers.DeleteJobVideo)
		job.DELETE("/delete/title/:id", controllers.DeleteJobTitleMedia)
	}

	user := r.Group("/users")
	{
		user.GET("/", controllers.GetUsers)                                  // Get all users
		user.GET("/:id", controllers.GetUserByID)                            // Get user by ID
		user.GET("/advisor/list", controllers.GetUserAdvisorList)            // Get advisor list
		user.GET("/advisor/users", controllers.GetAdvisorUsers)              // Get paginated advisor users with details
		user.GET("/agent-staff/select", controllers.SelectUsersAgentStaff)   // New agent staff select
		user.GET("/select", controllers.SelectUsers)                         // New agent staff select
		user.GET("/reset/password", controllers.GetResetPassword)            // Reset password
		user.GET("/reset/password/admin", controllers.GetResetPasswordAdmin) // Reset password
		user.GET("/profile/:id", controllers.GetProfile)                     // Login user by phone

		user.POST("/login", controllers.LoginUserByPhone)              // Login user by phone
		user.POST("/login/user", controllers.LoginUser)                // Login user
		user.POST("/login/admin", controllers.LoginUserAdmin)          // Login user by phone
		user.POST("/validate/phone", controllers.ValidateByPhone)      // Login user by phone
		user.POST("/register", controllers.RegisterUser)               // Register a new user
		user.POST("/register/admin", controllers.RegisterAdmin)        // Register a new user
		user.POST("/register/device", controllers.RegisterDeviceToken) // Register device token

		user.PUT("/update/:id", controllers.UpdateUserByID)                // Update user details
		user.PUT("/update/admin/:id", controllers.UpdateUserAdmin)         // Update user details
		user.PUT("/reset/password/:id", controllers.ResetPassword)         // Reset password
		user.PUT("/changepassword/:id", controllers.ChangeUserPassword)    // Change user password
		user.PUT("/role/status/:id", controllers.UpdateRoleStatus)         // Update role status
		user.PUT("/map/status/:id", controllers.UpdateMapUserJobStatusV2)  // Update map user job status
		user.PUT("/advisor/payment/:id", controllers.UpdateAdvisorPayment) // Update advisor payment

		user.DELETE("/:id", controllers.DeleteUsers) // Get all users
	}

	master := r.Group("/master")
	{
		// TemplateMaster
		master.GET("/template/plans", controllers.GetTemplateMasterPlans)         // Create a new template
		master.GET("/template/plans/:id", controllers.GetTemplateMasterPlansByID) // Create a new template
		master.GET("/template/plans/select", controllers.SelectTemplateMaster)
		master.PUT("/template/status/:id", controllers.UpdateTemplateMasterStatusV2) // Update TemplateMaster status
		master.PUT("/template/plans/:id", controllers.UpdateTemplateMaster)          // Update an existing template
		master.POST("/template/plans", controllers.CreateTemplateMaster)             // Create a new template
		master.DELETE("/template/plans/:id", controllers.RemoveTemplateMaster)       // Delete an existing template

		// Document
		master.GET("/document", controllers.GetJobDocuments)
		master.GET("/document/:id", controllers.GetJobDocumentsByID)
		master.POST("/document", controllers.CreateJobDocument)
		master.PUT("/document/:id", controllers.UpdateJobDocument)
		master.DELETE("/document/:id", controllers.DeleteJobDocument)

		master.GET("/jobtype/:jobType/templates", controllers.GetTemplatesByJobType) // Get templates by JobType
		master.PUT("/jobtype/status/:id", controllers.UpdateJobTypeStatusV2)         // Update JobType status

		master.PUT("/plan/status/:id", controllers.UpdatePlanMasterStatusV2)      // Update PlanMaster status
		master.PUT("/activity/status/:id", controllers.UpdateActivityJobStatusV2) // Update ActivityJob status
	}

	otp := r.Group("/otp")
	{
		otp.POST("/request", controllers.RequestOTP) // Route for requesting OTP
		otp.POST("/verify", controllers.VerifyOTP)   // Route for verifying OTP
	}

	mapUserJob := r.Group("/mapuserjob")
	{
		mapUserJob.GET("", controllers.GetMapUserJobByRole)  // Accepts JSON body for role-based filtering
		mapUserJob.GET("/activity", controllers.GetActivity) // Accepts JSON body for role-based filtering
		mapUserJob.GET("/list", controllers.MatchUser)
		mapUserJob.GET("/list/:id", controllers.MatchUserId)

		mapUserJob.POST("", controllers.InsertMapUserJob)       // Insert mapping
		mapUserJob.PUT("/assigned", controllers.UpdateAssigned) // Update assigned
		mapUserJob.DELETE("", controllers.DeleteMapUserJob)     // Delete mapping

	}

	dashboard := r.Group("/dashboard")
	{
		dashboard.GET("", controllers.GetDashboardSummary)
	}

	visitorsSummary := r.Group("/visitorssummary")
	{
		visitorsSummary.GET("", controllers.GetAllVisitorsSummary)
		visitorsSummary.GET(":id", controllers.GetVisitorsSummaryByID)
		visitorsSummary.POST("", controllers.CreateVisitorsSummary)
		// visitorsSummary.PUT(":id", controllers.UpdateVisitorsSummary)
		// visitorsSummary.DELETE(":id", controllers.DeleteVisitorsSummary)
	}

	notification := r.Group("/notifications")
	{
		notification.GET("/admin", controllers.GetNotiByRole)
		notification.GET("", controllers.GetNotificationsWithPagination)
		notification.POST("", controllers.CreateNotificationApi)
		notification.PUT(":id/read", controllers.UpdateNotificationIsRead)
		notification.POST("/to/users", controllers.CreateNotificationToUsersApi)
	}

	planMaster := r.Group("/planmaster")
	{
		planMaster.GET("", controllers.GetPlanMastersByJobAndUser)
		planMaster.POST("", controllers.CreatePlanMasters)              // Create multiple PlanMaster records
		planMaster.POST("/add", controllers.CreatePlanMasterAdd)        // Create multiple PlanMaster records
		planMaster.POST("/add/sub", controllers.CreatePlanMasterAddSub) // Create multiple PlanMaster records
		planMaster.PUT("/:id/name", controllers.UpdatePlanMasterName)
		planMaster.PUT("/:id/detail", controllers.UpdatePlanMasterDetail)                   // Update the Detail field by ID
		planMaster.PUT("/:id/subdetail", controllers.UpdatePlanMasterSubDetail)             // Update the SubDetail field by ID
		planMaster.PUT("/active/:id", controllers.UpdatePlanMasterActive)                   // Update the Active field by ID
		planMaster.PUT("/:id/attractfile", controllers.UpdatePlanMasterAttractFile)         // Update the AttractFile field by ID
		planMaster.PUT("/UpdatePlanMasterStatusAll", controllers.UpdatePlanMasterStatusAll) // Update the Active field by ID
		planMaster.PUT("/cancel", controllers.CancelPlanMaster)                             // Update the Active field by ID

		planMaster.DELETE("/:id/attractfile", controllers.DeletePlanMasterFile) // Update the AttractFile field by ID
		planMaster.DELETE("/:id", controllers.DeletePlanMaster)
	}

	status := r.Group("/status")
	{
		status.PUT("/user/:id", controllers.UpdateUserStatus) // Update user status
		status.PUT("/job/:id", controllers.UpdateJobStatus)
		status.PUT("/jobtype/:id", controllers.UpdateJobTypeStatus)
		status.PUT("/company/:id", controllers.UpdateCompanyStatus)
		status.PUT("/activityjob/:id", controllers.UpdateActivityJobStatus)
		status.PUT("/templatemaster/:id", controllers.UpdateTemplateMasterStatus)
		status.PUT("/planmaster/:id", controllers.UpdatePlanMasterStatus)
		status.PUT("/role/:id", controllers.UpdateRoleStatus)
		status.PUT("/jobmanpower/:id", controllers.UpdateJobManpowerStatus)
	}

	jobManpowerGroup := r.Group("/jobmanpower")
	{
		jobManpowerGroup.GET("", controllers.GetJobManpowers)        // List all JobManpower records
		jobManpowerGroup.GET("/:id", controllers.GetJobManpowerByID) // Get JobManpower by ID
		jobManpowerGroup.GET("/select", controllers.SelectManpower)  // SelectManpower route
		jobManpowerGroup.POST("", controllers.CreateJobManpower)
		jobManpowerGroup.PUT("/:id", controllers.UpdateJobManpower) // Update JobManpower record
		jobManpowerGroup.PUT("/:id/certificate", controllers.UpdateJobManpowerCertificate)
		jobManpowerGroup.DELETE("/:id", controllers.DeleteJobManpower)
	}

	activitySystem := r.Group("/activity")
	{
		activitySystem.POST("/logs", controllers.AddOrUpdateActivityLogController)  // เพิ่มหรืออัปเดตข้อมูลใน activity_logs
		activitySystem.GET("/stats", controllers.GetActivityStatsController)        // ดึงข้อมูลสถิติของกิจกรรมตามวันที่และประเภท
		activitySystem.DELETE("/logs/:id", controllers.DeleteActivityLogController) // ลบข้อมูลใน activity_logs ตาม ID
		activitySystem.GET("/logs/:id", controllers.GetActivityLogByIDController)   // ดึงข้อมูลกิจกรรมตาม ID
	}

	role := r.Group("/role")
	{
		// Role-Permission endpoints (must be before /:id routes)
		role.GET("/:id/permissions", controllers.GetRolePermissions)                         // List permissions for a role
		role.POST("/:id/permissions", controllers.AssignPermissionsToRole)                   // Assign permissions to role (replace all)
		role.DELETE("/:id/permissions/:permission_id", controllers.RemovePermissionFromRole) // Remove a permission from role

		role.GET("", controllers.GetRoles)          // Get all Roles
		role.POST("", controllers.CreateRole)       // Create new Role
		role.PUT("/:id", controllers.UpdateRole)    // Update Role
		role.DELETE("/:id", controllers.DeleteRole) // Delete Role
	}

	permission := r.Group("/permission")
	{
		permission.GET("", controllers.GetPermissions)          // List all permissions
		permission.POST("", controllers.CreatePermission)       // Create new permission
		permission.PUT("/:id", controllers.UpdatePermission)    // Update permission
		permission.DELETE("/:id", controllers.DeletePermission) // Delete permission
	}

	other := r.Group("/other")
	{
		other.GET("", controllers.GetOthers)              // Get all others
		other.GET("/:id", controllers.GetOtherByID)       // Get other by ID
		other.GET("/key/:key", controllers.GetOtherByKey) // Get other by key
		other.POST("", controllers.CreateOther)           // Create new other
		other.PUT("/:id", controllers.UpdateOther)        // Update other
		other.DELETE("/:id", controllers.DeleteOther)     // Delete other
	}

	keyMobile := r.Group("/keymobile")
	{
		keyMobile.GET("/:userId", controllers.GetKeyMobileByUserID)
		keyMobile.PUT("/:userId", controllers.UpdateKeyMobileByUserID)
	}

	aboutGroup := r.Group("/abouts")
	{
		aboutGroup.GET("", controllers.GetAllAbouts)
		aboutGroup.GET("/:id", controllers.GetAboutByID)
		aboutGroup.GET("/type/:typeId", controllers.GetAboutsByTypeId) // เพิ่มเส้นทางใหม่
		aboutGroup.POST("", controllers.CreateAbout)
		aboutGroup.POST("/update/image/:id", controllers.UpdateAboutImage)

		aboutGroup.PUT("/:id", controllers.UpdateAbout)
		aboutGroup.DELETE("/:id", controllers.DeleteAbout)
	}

	SumaryReport := r.Group("/sumaryreport")
	{
		// Regular JSON endpoints
		SumaryReport.GET("/interestedusers", controllers.GetInterestedUsers)
		SumaryReport.GET("/jobapplicants", controllers.GetJobApplicants)
		SumaryReport.GET("/referralapplicants", controllers.GetReferralApplicants)

		// Export endpoints (Excel)
		exportGroup := SumaryReport.Group("/export")
		{
			exportGroup.GET("/interestedusers", controllers.GetInterestedUsers)
			exportGroup.GET("/jobapplicants", controllers.GetJobApplicants)
			exportGroup.GET("/referralapplicants", controllers.GetReferralApplicants)
		}
	}

	// Initialize S3 service and controller
	s3Service := services.NewS3Service() // Now reads config from environment variables
	s3Controller := controllers.NewS3Controller(s3Service)

	// S3 routes
	s3Group := r.Group("/s3")
	{
		s3Group.GET("/files", s3Controller.ListFilesController)                            // List all files
		s3Group.GET("/file/:key", s3Controller.GetFileController)                          // Get a file by key
		s3Group.GET("/download/uploads/:bucket/:key", s3Controller.DownloadFileController) // Download a file by key

		s3Group.POST("", s3Controller.UploadFileController)             // Upload a file
		s3Group.PUT("/file/:key", s3Controller.UpdateFileController)    // Update a file by key
		s3Group.DELETE("/file/:key", s3Controller.DeleteFileController) // Delete a file by key
	}

	// Admin Logs routes
	adminLogsGroup := r.Group("/adminlogs")
	{
		adminLogsGroup.GET("", controllers.GetLogs)          // Get all logs with pagination
		adminLogsGroup.GET("/:id", controllers.GetLogByID)   // Get log by ID
		adminLogsGroup.GET("/export", controllers.ExportLog) // Get log by user ID
		adminLogsGroup.POST("", controllers.CreateLog)       // Create a new log
		adminLogsGroup.PUT("/:id", controllers.UpdateLog)    // Update a log
		adminLogsGroup.DELETE("/:id", controllers.DeleteLog) // Delete a log
	}

	version := r.Group("/version")
	{
		version.GET("", controllers.GetVersion)
	}

	return r
}
