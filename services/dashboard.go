package services

import (
	"job-connect-api/utils"
	"strings"
)

type JobTopTen struct {
	Interested int    `json:"Interested"`
	Title      string `json:"title"`
	TitleMedia string `json:"title_media"`
}

type DashboardSummary struct {
	Applicants      int               `json:"Applicants"`
	Activity        int               `json:"activity"`
	ActivityDelayed int               `json:"activityDelayed"`
	ActivitySuccess int               `json:"activitySuccess"`
	JobTopTen       []JobTopTen       `json:"jobTopTen"`
	VisitorsSummary []VisitorsSummary `json:"visitorsSummary"`
}

type VisitorsSummary struct {
	Date             string `json:"date"`
	ApplicationCount int    `json:"application_count"`
	WebsiteCount     int    `json:"website_count"`
}

func GetDashboardSummary(role, userID string) (DashboardSummary, error) {
	db := utils.DB
	var visitors []VisitorsSummary
	db.Raw(`SELECT to_char(date, 'YYYY-MM-DD') as date, application_count, website_count FROM visitors_summary ORDER BY date DESC LIMIT 30`).Scan(&visitors)

	var summary DashboardSummary
	var err error

	// 1. Applicants
	switch strings.ToLower(role) {
	case "staff":
		innerQuery := `SELECT u.id, ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY muj.status DESC) as row_num
				FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				left join jobs j on j.id = muj.job_id
				left join companies c on c.id = j.company_id
				left join job_manpowers jm on jm.id = j.job_manpower_id
				WHERE (muj.assigned = ? OR muj.assigned = '' OR muj.assigned IS NULL)`

		countQuery := `SELECT COUNT(DISTINCT x.id) FROM (` + innerQuery + `) x WHERE x.row_num = 1`

		// Execute the raw SQL query
		db.Raw(countQuery, userID).Scan(&summary.Applicants)
	case "owner":
		db.Raw(`SELECT COUNT(DISTINCT muj.id) FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				left join jobs j on j.id = muj.job_id
				left join companies c on c.id = j.company_id
				left join job_manpowers jm on jm.id = j.job_manpower_id
				WHERE j.company_id = ?`, userID).Scan(&summary.Applicants)
	case "manpower":
		innerQuery := `
		SELECT u.id, 
			   ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY muj.status DESC) AS row_num
		FROM map_user_jobs muj
		INNER JOIN users u ON u.id = muj.user_id
		LEFT JOIN jobs j ON j.id = muj.job_id
		LEFT JOIN companies c ON c.id = j.company_id
		LEFT JOIN job_manpowers jm ON jm.id = j.job_manpower_id
		WHERE j.job_manpower_id = ?`

		countQuery := `SELECT COUNT(DISTINCT x.id) FROM (` + innerQuery + `) x WHERE x.row_num = 1`

		// Execute the raw SQL query
		db.Raw(countQuery, userID).Scan(&summary.Applicants)
		// db.Raw(`SELECT COUNT(*) FROM (SELECT muj.user_id FROM map_user_jobs muj LEFT JOIN users u ON u.id = muj.user_id LEFT JOIN jobs j ON muj.job_id = j.id WHERE j.job_manpower_id = ? OR muj.assigned = '' OR muj.assigned IS NULL GROUP BY muj.user_id) AS grouped_users`, userID).Scan(&summary.Applicants)
	case "admin", "supperadmin":
		db.Raw(`SELECT COUNT(*)
					FROM (
						SELECT u.id, muj.id as map_user_job_id, u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status,
							ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY muj.status DESC) as row_num
						FROM map_user_jobs muj
							left join jobs j on j.id = muj.job_id
							left join companies c on c.id = j.company_id
							left join job_manpowers jm on jm.id = j.job_manpower_id
						INNER JOIN users u ON u.id = muj.user_id
					) x
					WHERE x.row_num = 1`).Scan(&summary.Applicants)
	}

	// 2. Activity
	switch strings.ToLower(role) {
	case "staff":
		db.Raw(`select COUNT(*) from map_user_jobs muj left join users u on u.id = muj.user_id where muj.assigned = ?`, userID).Scan(&summary.Activity)
	case "owner":
		db.Raw(`select COUNT(*) from map_user_jobs muj left join users u on u.id = muj.user_id left join jobs j on muj.job_id = j.id where j.company_id = ? and muj.status = true`, userID).Scan(&summary.Activity)
	case "manpower":
		db.Raw(`select COUNT(*) from map_user_jobs muj left join users u on u.id = muj.user_id left join jobs j on muj.job_id = j.id WHERE j.company_id IN (SELECT DISTINCT company_id FROM jobs WHERE job_manpower_id = ?) and muj.status = true`, userID).Scan(&summary.Activity)
	case "admin", "supperadmin":
		db.Raw(`select COUNT(*) from map_user_jobs muj where muj.status = true`).Scan(&summary.Activity)
	}

	// 3. ActivityDelayed
	switch strings.ToLower(role) {
	case "staff":
		db.Raw(`select COUNT(*) from map_user_jobs muj left join users u on u.id = muj.user_id where muj.assigned = ? and muj.status = true and muj.created_at < NOW() - INTERVAL '90 days'`, userID).Scan(&summary.ActivityDelayed)
	case "owner":
		db.Raw(`select COUNT(*) from map_user_jobs muj left join users u on u.id = muj.user_id left join jobs j on muj.job_id = j.id where j.company_id = ? and muj.status = true and muj.created_at < NOW() - INTERVAL '90 days'`, userID).Scan(&summary.ActivityDelayed)
	case "manpower":
		db.Raw(`select COUNT(*) from map_user_jobs muj left join users u on u.id = muj.user_id left join jobs j on muj.job_id = j.id WHERE j.company_id IN (SELECT DISTINCT company_id FROM jobs WHERE job_manpower_id = ?) and muj.status = true and muj.created_at < NOW() - INTERVAL '90 days'`, userID).Scan(&summary.ActivityDelayed)
	case "admin", "supperadmin":
		db.Raw(`select COUNT(*) from map_user_jobs muj left join users u on u.id = muj.user_id where muj.status = true and muj.created_at < NOW() - INTERVAL '90 days'`).Scan(&summary.ActivityDelayed)
	}

	// 4. ActivitySuccess
	switch strings.ToLower(role) {
	case "staff":
		db.Raw(`SELECT COUNT(*) FROM map_user_jobs muj WHERE muj.assigned = ? AND muj.status = true AND NOT EXISTS (SELECT 1 FROM plan_master_models pmm WHERE pmm.map_user_job_id = muj.id AND pmm.status = false)`, userID).Scan(&summary.ActivitySuccess)
	case "owner":
		db.Raw(`SELECT COUNT(*) FROM map_user_jobs muj LEFT JOIN users u ON u.id = muj.user_id LEFT JOIN jobs j ON muj.job_id = j.id WHERE j.company_id = ? AND muj.status = true AND NOT EXISTS (SELECT 1 FROM plan_master_models pmm WHERE pmm.map_user_job_id = muj.id AND pmm.status = false)`, userID).Scan(&summary.ActivitySuccess)
	case "manpower":
		db.Raw(`SELECT COUNT(*) FROM map_user_jobs muj LEFT JOIN users u ON u.id = muj.user_id LEFT JOIN jobs j ON muj.job_id = j.id WHERE j.company_id IN (SELECT DISTINCT company_id FROM jobs WHERE job_manpower_id = ?) AND muj.status = true AND NOT EXISTS (SELECT 1 FROM plan_master_models pmm WHERE pmm.map_user_job_id = muj.id AND pmm.status = false)`, userID).Scan(&summary.ActivitySuccess)
	case "admin", "supperadmin":
		db.Raw(`SELECT COUNT(*) FROM map_user_jobs muj LEFT JOIN users u ON u.id = muj.user_id WHERE muj.status = true AND NOT EXISTS (SELECT 1 FROM plan_master_models pmm WHERE pmm.map_user_job_id = muj.id AND pmm.status = false)`).Scan(&summary.ActivitySuccess)
	}

	summary.JobTopTen, err = GetJobTopTen(role, userID)
	summary.VisitorsSummary = visitors
	return summary, err
}

// GetJobTopTen returns top 10 jobs by interested count for the dashboard
func GetJobTopTen(role, userID string) ([]JobTopTen, error) {
	db := utils.DB
	var jobTopTen []JobTopTen

	switch strings.ToLower(role) {
	case "staff":
		db.Raw(`SELECT COUNT(*) AS Interested, j.title, j.title_media FROM map_user_jobs muj LEFT JOIN jobs j ON j.id = muj.job_id WHERE muj.assigned = ? GROUP BY j.title, j.title_media ORDER BY Interested DESC LIMIT 10`, userID).Scan(&jobTopTen)
	case "owner":
		db.Raw(`SELECT COUNT(*) AS Interested, j.title, j.title_media FROM map_user_jobs muj LEFT JOIN jobs j ON muj.job_id = j.id WHERE j.company_id = ? GROUP BY j.title, j.title_media ORDER BY Interested DESC LIMIT 10`, userID).Scan(&jobTopTen)
	case "manpower":
		db.Raw(`SELECT COUNT(*) AS Interested, j.title, j.title_media FROM map_user_jobs muj LEFT JOIN jobs j ON muj.job_id = j.id WHERE j.company_id IN (SELECT DISTINCT company_id FROM jobs WHERE job_manpower_id = ?) GROUP BY j.title, j.title_media ORDER BY Interested DESC LIMIT 10`, userID).Scan(&jobTopTen)
	case "admin", "supperadmin":
		db.Raw(`SELECT COUNT(*) AS Interested, j.title, j.title_media FROM map_user_jobs muj LEFT JOIN jobs j ON muj.job_id = j.id GROUP BY j.title, j.title_media ORDER BY Interested DESC LIMIT 10`).Scan(&jobTopTen)
	}
	return jobTopTen, nil
}
