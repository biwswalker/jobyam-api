package services

import (
	"fmt"
	"job-connect-api/models"
	"job-connect-api/utils"
	"strings"

	"gorm.io/gorm"
)

type JobManpowerDetail struct {
	gorm.Model
}

func (JobManpowerDetail) TableName() string {
	return "job_manpowers"
}

func SearchJobsService(search string, query string, userType string, userId string, jobManpowerId string, companyId string, role string, page, limit int) ([]models.JobResponse, int64, error) {
	var allJobs []models.JobResponse
	var totalCount int64

	// Get score 10 jobs (only on first page, not counted in pagination)
	if page == 1 {
		score10Jobs, err := getJobsByScore(10, search, query, userType, userId, jobManpowerId, companyId, role)
		if err != nil {
			return nil, 0, err
		}
		allJobs = append(allJobs, score10Jobs...)
	}

	score20Jobs, total20, err := getPaginatedJobsByScore(20, search, query, userType, userId, jobManpowerId, companyId, role, page, limit)
	if err != nil {
		return nil, 0, err
	}

	allJobs = append(allJobs, score20Jobs...)
	totalCount = total20

	return allJobs, totalCount, nil
}

func getJobsByScore(score int, search string, query, userType, userId, jobManpowerId, companyId, role string) ([]models.JobResponse, error) {
	queryStr, params, err := buildBaseJobsQuery(score, search, query, userType, userId, jobManpowerId, companyId, role)
	if err != nil {
		return nil, err
	}

	var jobsData []models.JobResponse
	if err := utils.DB.Raw(queryStr, params...).Scan(&jobsData).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch jobs: %v", err)
	}
	if len(jobsData) == 0 {
		return nil, nil
	}

	if err := fetchRelatedJobData(&jobsData); err != nil {
		return nil, err
	}

	return jobsData, nil
}

func fetchRelatedJobData(jobs *[]models.JobResponse) error {
	if len(*jobs) == 0 {
		return nil
	}

	jobIDs := make([]string, 0, len(*jobs))
	for _, job := range *jobs {
		jobIDs = append(jobIDs, job.ID.String())
	}
	type ImageData struct {
		JobID    string `gorm:"column:job_id"`
		ImageURL string `gorm:"column:image_url"`
	}
	var images []ImageData
	if err := utils.DB.Table("images").
		Where("job_id IN ?", jobIDs).
		Find(&images).Error; err != nil {
		fmt.Printf("Error fetching job images: %v\n", err)
	}

	imagesByJobID := make(map[string][]string)
	for _, img := range images {
		imagesByJobID[img.JobID] = append(imagesByJobID[img.JobID], img.ImageURL)
	}

	type VideoData struct {
		JobID    string `gorm:"column:job_id"`
		VideoURL string `gorm:"column:video_url"`
	}
	var videos []VideoData
	if err := utils.DB.Table("videos").
		Where("job_id IN ?", jobIDs).
		Find(&videos).Error; err != nil {
		// Log error but continue
		fmt.Printf("Error fetching job videos: %v\n", err)
	}

	// Group videos by job ID
	videosByJobID := make(map[string][]string)
	for _, vid := range videos {
		videosByJobID[vid.JobID] = append(videosByJobID[vid.JobID], vid.VideoURL)
	}

	// Update jobs with media and manpower details
	for i := range *jobs {
		job := &(*jobs)[i]
		jobID := job.ID.String()

		// Set images and videos from the grouped data
		if imgList, exists := imagesByJobID[jobID]; exists {
			job.Images = imgList
		} else {
			job.Images = []string{}
		}

		if vidList, exists := videosByJobID[jobID]; exists {
			job.Videos = vidList
		} else {
			job.Videos = []string{}
		}

		// Fetch job manpower details if needed
		var jobManpower models.JobManpowerDetail
		err1 := utils.DB.Raw("SELECT * FROM job_manpowers WHERE id = ?", job.JobManpowerId).Scan(&jobManpower).Error
		if err1 == nil {
			job.JobManpowerDetail = &jobManpower
		} else {
			// Log the error but continue - this is a non-critical failure
			fmt.Printf("Error fetching job manpower details for ID %s: %v\n", job.JobManpowerId, err1)
		}
	}

	return nil
}

func getPaginatedJobsByScore(score int, search string, query, userType, userId, jobManpowerId, companyId, role string, page, limit int) ([]models.JobResponse, int64, error) {
	var jobsData []models.JobResponse
	var total int64
	baseQuery, params, err := buildBaseJobsQuery(score, search, query, userType, userId, jobManpowerId, companyId, role)
	if err != nil {
		return nil, 0, err
	}

	// Execute count query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM (%s) AS count_query", baseQuery)
	if err := utils.DB.Raw(countQuery, params...).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count jobs: %v", err)
	}

	// Apply pagination
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	// Add pagination to the query
	paginationQuery := fmt.Sprintf("%s LIMIT ? OFFSET ?", baseQuery)
	params = append(params, limit, offset)

	// Execute the paginated query
	if err := utils.DB.Raw(paginationQuery, params...).Scan(&jobsData).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to fetch jobs: %v", err)
	}

	// Fetch related data for each job
	if err := fetchRelatedJobData(&jobsData); err != nil {
		return nil, 0, err
	}

	return jobsData, total, nil
}

func buildBaseJobsQuery(score int, search string, query, userType, userId, jobManpowerId, companyId, role string) (string, []interface{}, error) {
	var params []interface{}

	condition := ""
	condition1 := ""
	condition2 := ""

	// Add user jobs condition if userId is provided
	if userId != "" {
		condition = `WITH user_jobs AS (
    SELECT DISTINCT ON (muj.job_id) muj.job_id
    FROM public.map_user_jobs muj
    WHERE muj.user_id = ?
)`
		params = append(params, userId)
		condition1 = `, CASE 
        WHEN uj.job_id IS NOT NULL THEN true
        ELSE false 
    END AS is_like`
		condition2 = ` LEFT JOIN user_jobs uj ON uj.job_id = jobs.id `
	} else {
		condition1 = `, FALSE AS is_like`
	}

	sql := condition + `
SELECT 
    jobs.id,
    jobs.title, 
    jobs.title_media, 
    jobs.job_owner, 
    jobs.job_manpower_id, 
    jobs.score, 
    -- jobs.salary_start AS job_salary, 
CASE 
    WHEN jobs.salary_end IS NULL OR jobs.salary_end = '' THEN jobs.salary_start
    ELSE CONCAT(jobs.salary_start, ' - ', jobs.salary_end) 
END AS job_salary,
    CONCAT(jobs.start_date, ' - ', jobs.end_date) AS job_date, 
    CONCAT(jobs.time_start, ' - ', jobs.time_end) AS job_time, 
    jobs.description, 
    jobs.qualifications, 
    jobs.address, 
    jobs.accepting_position,
    jobs.location, 
    jobs.status,
	jobs.working_hours_per_week,
    jobs.candidate_criteria, 
    companies.name AS company_name, 
    job_types.id AS job_type_id,
    job_manpowers.id AS job_manpower_id,
    job_manpowers.name AS job_manpower_name,
    companies.id AS company_id,
    job_types.name AS job_type_name ` + condition1 + `
FROM jobs
LEFT JOIN companies ON companies.id = jobs.company_id
LEFT JOIN job_types ON job_types.id = jobs.job_type_id
LEFT JOIN job_manpowers ON job_manpowers.id = jobs.job_manpower_id
` + condition2 + `WHERE 1=1`

	if userType != "admin" {
		sql += ` AND jobs.status = true`
	}
	if query != "" {
		sql += ` AND (jobs.title LIKE ? OR jobs.description LIKE ?)`
		params = append(params, "%"+query+"%", "%"+query+"%")
	}

	if strings.ToLower(role) == "manpower" && jobManpowerId != "" {
		sql += ` AND jobs.job_manpower_id = ?`
		params = append(params, jobManpowerId)
	}

	if strings.ToLower(role) == "owner" && companyId != "" {
		sql += ` AND jobs.company_id = ?`
		params = append(params, companyId)
	}

	if search != "" {
		sql += ` AND (
			jobs.title LIKE ? OR
			job_manpowers.name LIKE ? OR
			companies.name LIKE ? OR
			jobs.salary_start LIKE ? OR
			job_types.name LIKE ?
		)`
		params = append(params, "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	// Filter by score if provided
	if score > 0 {
		sql += ` AND jobs.score >= ? AND jobs.score < ?`
		params = append(params, fmt.Sprintf("%d.00", score), fmt.Sprintf("%d.00", score+1))
	}

	// Order by score descending (highest score first)
	sql += ` ORDER BY jobs.score::numeric DESC`

	return sql, params, nil
}

func GetJobByID(jobID string) (*models.JobResponseByID, error) {
	var jobData models.JobResponseByID

	sql := `
SELECT 
    jobs.id,
    jobs.title, 
    jobs.title_media, 
    jobs.job_owner, 
    jobs.job_manpower_id, 
    jobs.score, 
    -- jobs.salary_start AS job_salary,
	CASE 
    WHEN jobs.salary_end IS NULL OR jobs.salary_end = '' THEN jobs.salary_start
    ELSE CONCAT(jobs.salary_start, ' - ', jobs.salary_end) 
END AS job_salary,
	jobs.salary_start AS salary_start,
    jobs.salary_end AS salary_end, 
    CONCAT(jobs.time_start, ' - ', jobs.time_end) AS job_time, 
    jobs.description, 
    jobs.qualifications, 
    jobs.address, 
    jobs.accepting_position,
    jobs.location, 
    jobs.status,
    jobs.candidate_criteria, 
	jobs.working_hours_per_week,
    companies.name AS company_name, 
    job_types.id AS job_type_id,
    job_manpowers.id AS job_manpower_id,
    companies.id AS company_id,
    job_types.name AS job_type_name,
    FALSE AS is_like
FROM jobs
LEFT JOIN companies ON companies.id = jobs.company_id
LEFT JOIN job_types ON job_types.id = jobs.job_type_id
LEFT JOIN job_manpowers ON job_manpowers.id = jobs.job_manpower_id
WHERE jobs.id = ?`

	// Execute the query
	err := utils.DB.Raw(sql, jobID).Scan(&jobData).Error
	if err != nil {
		return nil, err
	}

	var jobManpower models.JobManpowerDetail
	err1 := utils.DB.Raw("SELECT * FROM job_manpowers WHERE id = ?", jobData.JobManpowerId).Scan(&jobManpower).Error
	if err1 == nil {
		jobData.JobManpowerDetail = &jobManpower
	} else {
		// Log the error but continue - this is a non-critical failure
		fmt.Printf("Error fetching job manpower details for ID %s: %v\n", jobData.JobManpowerId, err)
	}

	// Fetch images for the job with their IDs
	type ImageData struct {
		ID       string `json:"id"`
		ImageURL string `json:"imageUrl"`
	}

	var images []ImageData
	err = utils.DB.Table("images").Select("id, image_url").Where("job_id = ?", jobData.ID).Scan(&images).Error
	if err == nil {
		// Convert to a format compatible with the existing structure
		imageData := make([]map[string]string, len(images))
		for i, img := range images {
			imageData[i] = map[string]string{
				"id":       img.ID,
				"imageUrl": img.ImageURL,
			}
		}
		jobData.ImagesWithID = imageData

		// Keep backward compatibility
		imageURLs := make([]string, len(images))
		for i, img := range images {
			imageURLs[i] = img.ImageURL
		}
		jobData.Images = imageURLs
	}

	// Fetch videos for the job with their IDs
	type VideoData struct {
		ID       string `json:"id"`
		VideoURL string `json:"videoUrl"`
	}

	var videos []VideoData
	err = utils.DB.Table("videos").Select("id, video_url").Where("job_id = ?", jobData.ID).Scan(&videos).Error
	if err == nil {
		// Convert to a format compatible with the existing structure
		videoData := make([]map[string]string, len(videos))
		for i, vid := range videos {
			videoData[i] = map[string]string{
				"id":       vid.ID,
				"videoUrl": vid.VideoURL,
			}
		}
		jobData.VideosWithID = videoData

		// Keep backward compatibility
		videoURLs := make([]string, len(videos))
		for i, vid := range videos {
			videoURLs[i] = vid.VideoURL
		}
		jobData.Videos = videoURLs
	}

	return &jobData, nil
}

func GetJobIsLike(userId string) ([]models.JobResponse, error) {
	params := []interface{}{userId}

	sql := `WITH user_jobs AS (
        SELECT DISTINCT ON (muj.job_id) muj.job_id
        FROM public.map_user_jobs muj
        WHERE muj.user_id = ?
    )
    SELECT 
        jobs.id,
        jobs.title, 
        jobs.title_media, 
        jobs.job_owner, 
        jobs.job_manpower_id, 
        jobs.score, 
        -- jobs.salary_start AS job_salary,
CASE 
    WHEN jobs.salary_end IS NULL OR jobs.salary_end = '' THEN jobs.salary_start
    ELSE CONCAT(jobs.salary_start, ' - ', jobs.salary_end) 
END AS job_salary,
        CONCAT(jobs.start_date, ' - ', jobs.end_date) AS job_date, 
        CONCAT(jobs.time_start, ' - ', jobs.time_end) AS job_time, 
        jobs.description, 
        jobs.qualifications, 
        jobs.address, 
        jobs.accepting_position,
        jobs.location, 
        jobs.status,
        jobs.working_hours_per_week,
        jobs.candidate_criteria, 
        companies.name AS company_name, 
        job_types.id AS job_type_id,
        job_manpowers.id AS job_manpower_id,
        job_manpowers.name AS job_manpower_name,
        companies.id AS company_id,
        job_types.name AS job_type_name,
        CASE 
            WHEN uj.job_id IS NOT NULL THEN true
            ELSE false 
        END AS is_like
    FROM jobs
    LEFT JOIN companies ON companies.id = jobs.company_id
    LEFT JOIN job_types ON job_types.id = jobs.job_type_id
    LEFT JOIN job_manpowers ON job_manpowers.id = jobs.job_manpower_id 
    LEFT JOIN user_jobs uj ON uj.job_id = jobs.id
    WHERE uj.job_id IS NOT NULL;`

	var jobsData []models.JobResponse
	if err := utils.DB.Raw(sql, params...).Scan(&jobsData).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch jobs: %w", err)
	}
	if len(jobsData) == 0 {
		return nil, nil
	}

	if err := fetchRelatedJobData(&jobsData); err != nil {
		return nil, fmt.Errorf("failed to fetch related job data: %w", err)
	}

	return jobsData, nil
}
