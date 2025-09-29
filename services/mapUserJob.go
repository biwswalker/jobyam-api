package services

import (
	"errors"
	"fmt"
	"job-connect-api/entity/users"
	"job-connect-api/models"
	"job-connect-api/utils"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrMappingExists = errors.New("mapping already exists")

const leftJoinJCMP = `left join jobs j on j.id = muj.job_id left join companies c on c.id = j.company_id left join job_manpowers jm on jm.id = j.job_manpower_id left join plan_master_models pmm on pmm.id = (select p1.id from plan_master_models p1 where p1.map_user_job_id = muj.id and p1.status = true and p1.active = false order by p1.sequence desc limit 1)`
const planSelect = `, pmm."sequence", pmm."name" as plan_name, pmm.updated_at as plan_date,`
const planSelectX = `, x."sequence", x.plan_name, x.plan_date,`
const groupBy = `GROUP BY muj.id, u.id, pmm."sequence", pmm."name", pmm.updated_at, u.phone, u.name, c.name, jm.name, u.contact_name, u.contact_number, u.birth_day, muj.assigned, muj.status`

func GetMapUserJob(c *gin.Context) ([]models.MatchUserResponse, int64, error) {
	// Get query parameters with defaults
	search := c.DefaultQuery("search", "")
	sortOrder := c.DefaultQuery("sortOrder", "asc")
	sortField := c.DefaultQuery("sortField", "name") // Default sort by name
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	// Call GetMapUserJobByRole with all required parameters
	return GetMapUserJobByRole("admin", "", true, search, sortField, sortOrder, page, limit)
}

func GetMapUserJobByRole(role string, userID string, checkStatus bool, search string, sortField, sortOrder string, page, limit int) ([]models.MatchUserResponse, int64, error) {
	var results []models.MatchUserResponse
	var query, countQuery string
	var args, countArgs []interface{}

	// For paging
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 10 // Default limit
	}
	if sortOrder != "desc" {
		sortOrder = "asc"
	}

	// Prepare search conditions
	search = strings.TrimSpace(search)
	searchConditions := ""
	if search != "" {
		search = "%" + search + "%"
		searchConditions = ` AND (
			u.phone ILIKE ? OR 
			LOWER(c.name) LIKE LOWER(?) OR 
			LOWER(jm.name) LIKE LOWER(?) OR 
			LOWER(u.name) LIKE LOWER(?)
		)`
	}

	switch strings.ToLower(role) {
	case "staff":
		if checkStatus {
			query = `
				SELECT u.id, muj.id as map_user_job_id` + planSelect + ` u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status
				FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE muj.assigned = ? AND muj.status = true`
			args = append(args, userID)
			if search != "" {
				query += searchConditions
				args = append(args, search, search, search, search)
			}
			query += `
			` + groupBy
		} else {
			query = `
				SELECT x.id, x.map_user_job_id` + planSelectX + ` x.phone, x.name, x.company, x.manpower, x.contact_name, x.contact_number, x.birth_day, x.age, x.assigned, x.status
				FROM (
					SELECT u.id, muj.id as map_user_job_id` + planSelect + ` u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status,
					ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY muj.status DESC) as row_num
					FROM map_user_jobs muj
					INNER JOIN users u ON u.id = muj.user_id
					` + leftJoinJCMP + `
					WHERE (muj.assigned = ? OR muj.assigned = '' OR muj.assigned IS NULL)`
			args = append(args, userID)
			if search != "" {
				query += searchConditions
				args = append(args, search, search, search, search)
			}
			query += `
			) x
			WHERE x.row_num = 1`
		}
	case "manpower":
		if checkStatus {
			query = `
				SELECT u.id, muj.id as map_user_job_id` + planSelect + ` u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status
				FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE jm.id = (SELECT manpower_id::uuid FROM users where id = ?) AND muj.status = true`
			args = append(args, userID)
			if search != "" {
				query += searchConditions
				args = append(args, search, search, search, search)
			}
			query += `
			` + groupBy
		} else {
			query = `
				SELECT x.id, x.map_user_job_id` + planSelectX + ` x.phone, x.name, x.company, x.manpower, x.contact_name, x.contact_number, x.birth_day, x.age, x.assigned, x.status
				FROM (
					SELECT u.id, muj.id as map_user_job_id` + planSelect + ` u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status,
					ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY muj.status DESC) as row_num
					FROM map_user_jobs muj
					INNER JOIN users u ON u.id = muj.user_id
					` + leftJoinJCMP + `
					WHERE jm.id = (SELECT manpower_id::uuid FROM users where id = ?) `
			args = append(args, userID)
			if search != "" {
				query += searchConditions
				args = append(args, search, search, search, search)
			}
			query += `
			) x
			WHERE x.row_num = 1`
		}
	case "agent":
		if checkStatus {
			query = `
				SELECT u.id, muj.id as map_user_job_id` + planSelect + ` u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status
				FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE muj.assigned = ? AND muj.status = true`
			args = append(args, userID)
			if search != "" {
				query += searchConditions
				args = append(args, search, search, search, search)
			}
			query += `
			` + groupBy
		}
	case "owner":
		if checkStatus {
			query = `
				SELECT u.id, muj.id as map_user_job_id` + planSelect + ` u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status
				FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE j.company_id = (select company_id::uuid from users where id = ?) AND muj.status = true`
			args = append(args, userID)
			if search != "" {
				query += searchConditions
				args = append(args, search, search, search, search)
			}
		} else {
			query = `
				SELECT u.id, muj.id as map_user_job_id` + planSelect + ` u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status
				FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE j.company_id = (select company_id::uuid from users where id = ?) `
			args = append(args, userID)
			if search != "" {
				query += searchConditions
				args = append(args, search, search, search, search)
			}
			query += `
			` + groupBy
		}
	case "admin", "supperadmin":
		if checkStatus {
			query = `SELECT u.id, muj.id as map_user_job_id` + planSelect + ` u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status
				FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE muj.status = true`
			if search != "" {
				query += searchConditions
				args = append(args, search, search, search, search)
			}
		} else {
			search = strings.TrimSpace(search)
			searchConditions := ""
			if search != "" {
				search = "%" + search + "%"
				searchConditions = ` AND (
					x.phone ILIKE ? OR 
					LOWER(x.company) LIKE LOWER(?) OR 
					LOWER(x.manpower) LIKE LOWER(?) OR 
					LOWER(x.name) LIKE LOWER(?)
				)`
			}

			query = `SELECT x.id, x.map_user_job_id` + planSelectX + ` x.phone, x.name, x.company, x.manpower, x.contact_name, x.contact_number, x.birth_day, x.age, x.assigned, x.status
					FROM (
						SELECT u.id, muj.id as map_user_job_id` + planSelect + ` u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status,
							ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY muj.status DESC) as row_num
						FROM map_user_jobs muj
							` + leftJoinJCMP + `
						INNER JOIN users u ON u.id = muj.user_id
					) x
					WHERE x.row_num = 1`
			if search != "" {
				query += " " + searchConditions
				args = append(args, search, search, search, search)
			}
		}

	default:
		return nil, 0, nil
	}

	// First, get the total count
	var total int64
	switch strings.ToLower(role) {
	case "staff":
		if checkStatus {
			countQuery = `SELECT COUNT(DISTINCT muj.id) FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE muj.assigned = ? AND muj.status = true`
			countArgs = []interface{}{userID}
			if search != "" {
				countQuery += " " + strings.TrimSpace(searchConditions)
				countArgs = append(countArgs, search, search, search, search)
			}
		} else {
			baseQuery := `
				SELECT u.id, ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY muj.status DESC) as row_num
				FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE (muj.assigned = ? OR muj.assigned = '' OR muj.assigned IS NULL)`
			if search != "" {
				baseQuery += " " + strings.TrimSpace(searchConditions)
			}
			countQuery = `SELECT COUNT(DISTINCT x.id) FROM (` + baseQuery + `) x WHERE x.row_num = 1`
			args := []interface{}{userID}
			if search != "" {
				args = append(args, search, search, search, search)
			}
			countArgs = append(countArgs, args...)
		}
	case "owner":
		if checkStatus {
			countQuery = `SELECT COUNT(DISTINCT muj.id) FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				left join jobs j on j.id = muj.job_id
				left join companies c on c.id = j.company_id
				left join job_manpowers jm on jm.id = j.job_manpower_id
				WHERE j.company_id = (select company_id::uuid from users where id = ?) AND muj.status = true`
			countArgs = []interface{}{userID}
			if search != "" {
				countQuery += searchConditions
				countArgs = append(countArgs, search, search, search, search)
			}
		} else {
			countQuery = `SELECT COUNT(DISTINCT muj.id) FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE j.company_id = (select company_id::uuid from users where id = ?) `
			countArgs = []interface{}{userID}
			if search != "" {
				countQuery += searchConditions
				countArgs = append(countArgs, search, search, search, search)
			}
		}
	case "manpower":
		if checkStatus {
			countQuery = `SELECT COUNT(DISTINCT muj.id) FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				left join jobs j on j.id = muj.job_id
				left join companies c on c.id = j.company_id
				left join job_manpowers jm on jm.id = j.job_manpower_id
				WHERE j.job_manpower_id = (SELECT manpower_id::uuid FROM users where id = ?) AND muj.status = true`
			countArgs = []interface{}{userID}
			if search != "" {
				countQuery += searchConditions
				countArgs = append(countArgs, search, search, search, search)
			}
		} else {
			countQuery = `
				SELECT u.id, ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY muj.status DESC) as row_num
				FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE jm.id = (SELECT manpower_id::uuid FROM users where id = ?) `
			countArgs = []interface{}{userID}
			if search != "" {
				countQuery += searchConditions
				countArgs = append(countArgs, search, search, search, search)
			}
			countQuery = `SELECT COUNT(DISTINCT x.id) FROM (` + countQuery + `) x WHERE x.row_num = 1`
		}
	case "agent":
		if checkStatus {
			countQuery = `SELECT COUNT(DISTINCT muj.id) FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE muj.assigned = ? AND muj.status = true`
			countArgs = []interface{}{userID}
			if search != "" {
				countQuery += " " + strings.TrimSpace(searchConditions)
				countArgs = append(countArgs, search, search, search, search)
			}
		}
	case "admin", "supperadmin":
		if checkStatus {
			countQuery = `SELECT COUNT(DISTINCT muj.id) FROM map_user_jobs muj
				INNER JOIN users u ON u.id = muj.user_id
				` + leftJoinJCMP + `
				WHERE muj.status = true`
			countArgs = []interface{}{}
			if search != "" {
				countQuery += searchConditions
				countArgs = append(countArgs, search, search, search, search)
			}
		} else {
			search = strings.TrimSpace(search)
			searchConditions := ""
			if search != "" {
				search = "%" + search + "%"
				searchConditions = ` AND (
					x.phone ILIKE ? OR 
					LOWER(x.company) LIKE LOWER(?) OR 
					LOWER(x.manpower) LIKE LOWER(?) OR 
					LOWER(x.name) LIKE LOWER(?)
				)`
			}

			countQuery = `SELECT COUNT(*)
					FROM (
						SELECT u.id, muj.id as map_user_job_id, u.phone, u.name, c.name as company, jm.name as manpower, u.contact_name, u.contact_number, u.birth_day, extract(year from AGE(u.birth_day)) as age, muj.assigned, muj.status,
							ROW_NUMBER() OVER (PARTITION BY u.id ORDER BY muj.status DESC) as row_num
						FROM map_user_jobs muj
							` + leftJoinJCMP + `
						INNER JOIN users u ON u.id = muj.user_id
					) x
					WHERE x.row_num = 1`
			countArgs = []interface{}{}
			if search != "" {
				countQuery += searchConditions
				countArgs = append(countArgs, search, search, search, search)
			}
		}
	default:
		return nil, 0, nil
	}

	// Execute count query
	if err := utils.DB.Raw(countQuery, countArgs...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	// Add pagination to the main query
	// Validate sort field to prevent SQL injection
	safeSortField := "u.name" // default sort field
	switch sortField {
	case "sequence":
		safeSortField = "pmm.sequence"
	case "name":
		safeSortField = "u.name"
	case "status":
		safeSortField = "muj.status"
	case "company":
		safeSortField = "c.name"
	case "manpower":
		safeSortField = "jm.name"
	}

	// Validate sort order
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "asc"
	}

	orderByClause := fmt.Sprintf("muj.status DESC, %s %s", safeSortField, sortOrder)
	if strings.Contains(query, "x.id") {
		// If it's a subquery with x alias
		orderByClause = fmt.Sprintf("x.status DESC, x.%s %s", sortField, sortOrder)
	}
	query = fmt.Sprintf("%s ORDER BY %s LIMIT %d OFFSET %d", query, orderByClause, limit, offset)

	// Execute main query
	if err := utils.DB.Raw(query, args...).Scan(&results).Error; err != nil {
		return nil, 0, err
	}

	return results, total, nil
}

func GetActivityService(role string, userID string, flag string) ([]models.MatchUserActivityResponse, error) {
	var results []models.MatchUserActivityResponse
	var query string
	var args []interface{}

	flagWhere := ""
	switch strings.ToLower(flag) {
	case "delayed":
		flagWhere = " WHERE muj.created_at < NOW() - INTERVAL '90 days'"
	case "success":
		flagWhere = " WHERE NOT EXISTS (SELECT 1 FROM plan_master_models pmm WHERE pmm.map_user_job_id = muj.id AND pmm.status = false)"
	}

	switch strings.ToLower(role) {
	case "staff":
		query = `
			select x.id, x.phone, x.name, x.contact_name, x.contact_number, x.birth_day, x.age, x.status, x.job_id, x.title, x.title_media, x.company, x.manpower, x.job_salary, x.job_date, x.job_time
			from (
				select u.id, u.phone, u.name, u.contact_name, u.contact_number, u.birth_day,
					extract(year from AGE(u.birth_day)) as age, muj.status, muj.job_id, j.title, j.title_media,
					c.name as company, jm.name as manpower, muj.assigned,
					CONCAT(j.salary_start, ' - ', j.salary_end) as job_salary,
					CONCAT(j.start_date, ' - ', j.end_date) as job_date,
					CONCAT(j.time_start, ' - ', j.time_end) as job_time,
					row_number() over (partition by u.id order by muj.status desc) as row_num
				from map_user_jobs muj
				left join users u on u.id = muj.user_id
				left join jobs j on j.id = muj.job_id
				left join companies c on c.id = j.company_id
				left join job_manpowers jm on jm.id = j.job_manpower_id 
			` + flagWhere + `
			) x
			where x.row_num = 1 and x.assigned = ? and x.status = true`
		args = append(args, userID)
	case "owner":
		query = `
			select x.id, x.phone, x.name, x.contact_name, x.contact_number, x.birth_day, x.age, x.status, x.job_id, x.title, x.title_media, x.company, x.manpower, x.job_salary, x.job_date, x.job_time
			from (
				select u.id, u.phone, u.name, u.contact_name, u.contact_number, u.birth_day,
					extract(year from AGE(u.birth_day)) as age, muj.status, muj.job_id, j.title, j.title_media, c.name as company, jm.name as manpower, j.company_id,
					CONCAT(j.salary_start, ' - ', j.salary_end) as job_salary,
					CONCAT(j.start_date, ' - ', j.end_date) as job_date,
					CONCAT(j.time_start, ' - ', j.time_end) as job_time,
					row_number() over (partition by u.id order by muj.status desc) as row_num
				from map_user_jobs muj
				left join users u on u.id = muj.user_id
				left join jobs j on j.id = muj.job_id
				left join job_manpowers jm on jm.id = j.job_manpower_id
				left join companies c on c.id = j.company_id
			` + flagWhere + `
			) x
			where x.row_num = 1 and x.company_id = (select company_id::uuid from users where id = ?) and x.status = true`
		args = append(args, userID)
	case "manpower":
		query = `
			select x.id, x.phone, x.name, x.contact_name, x.contact_number, x.birth_day, x.age, x.status, x.job_id, x.title, x.title_media, x.company, x.manpower, x.job_salary, x.job_date, x.job_time
			from (
				select u.id, u.phone, u.name, u.contact_name, u.contact_number, u.birth_day,
					extract(year from AGE(u.birth_day)) as age, muj.status, muj.job_id, j.title, j.title_media, c.name as company, jm.name as manpower, j.job_manpower_id,
					CONCAT(j.salary_start, ' - ', j.salary_end) as job_salary,
					CONCAT(j.start_date, ' - ', j.end_date) as job_date,
					CONCAT(j.time_start, ' - ', j.time_end) as job_time,
					row_number() over (partition by u.id order by muj.status desc) as row_num
				from map_user_jobs muj
				left join users u on u.id = muj.user_id
				left join jobs j on j.id = muj.job_id
				left join job_manpowers jm on jm.id = j.job_manpower_id
				left join companies c on c.id = j.company_id
			` + flagWhere + `
			) x
			where x.row_num = 1 and x.job_manpower_id = (select manpower_id::uuid from users where id = ?) and x.status = true`
		args = append(args, userID)
	case "agent":
		query = `
			select x.id, x.phone, x.name, x.contact_name, x.contact_number, x.birth_day, x.age, x.status, x.job_id, x.title, x.title_media, x.company, x.manpower, x.job_salary, x.job_date, x.job_time
			from (
				select u.id, u.phone, u.name, u.contact_name, u.contact_number, u.birth_day,
					extract(year from AGE(u.birth_day)) as age, muj.status, muj.job_id, j.title, j.title_media, c.name as company, jm.name as manpower, muj.agent_key,
					CONCAT(j.salary_start, ' - ', j.salary_end) as job_salary,
					CONCAT(j.start_date, ' - ', j.end_date) as job_date,
					CONCAT(j.time_start, ' - ', j.time_end) as job_time,
					row_number() over (partition by u.id order by muj.status desc) as row_num
				from map_user_jobs muj
				left join users u on u.id = muj.user_id
				left join jobs j on j.id = muj.job_id
				left join job_manpowers jm on jm.id = j.job_manpower_id
				left join companies c on c.id = j.company_id
			` + flagWhere + `
			) x
			where x.row_num = 1 and x.agent_key = (select agent_key from users where id = ?) and x.status = true`
		args = append(args, userID)
	case "admin", "supperadmin":
		query = `
		select x.id, x.phone, x.name, x.contact_name, x.contact_number, x.birth_day, x.age, x.status, x.job_id, x.title, x.title_media,x.company,x.manpower, x.job_salary, x.job_date, x.job_time
		from (
			select u.id, u.phone, u.name, u.contact_name, u.contact_number, u.birth_day,
				extract(year from AGE(u.birth_day)) as age, muj.status, muj.job_id, j.title, j.title_media, c.name as company, jm.name as manpower,
				CONCAT(j.salary_start, ' - ', j.salary_end) as job_salary,
				CONCAT(j.start_date, ' - ', j.end_date) as job_date,
				CONCAT(j.time_start, ' - ', j.time_end) as job_time,
				row_number() over (partition by u.id order by muj.status desc) as row_num
			from map_user_jobs muj
			left join users u on u.id = muj.user_id
			left join jobs j on j.id = muj.job_id
			left join job_manpowers jm on jm.id = j.job_manpower_id
			left join companies c on c.id = j.company_id` + flagWhere + ` and muj.status = true
		) x
		where x.row_num = 1 and x.status = true`

	default:
		return nil, nil
	}

	if err := utils.DB.Raw(query, args...).Scan(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func GetMapUserJobByUserId(c *gin.Context, userID string) ([]models.MatchUserJobResponse, error) {
	// สร้าง slice ว่างแทนการประกาศตัวแปร results อย่างเดียว
	results := make([]models.MatchUserJobResponse, 0)

	// Raw query joining the related tables
	query := `
select
    distinct 
    muj.id as map_user_job_id,
    j.id as job_id,
    j.title as job,
    j.title_media,
    c.name as company,
    jt."name" as job_type_name,
    jt.sub_name,
    muj.created_at,
    muj.status,
    j.score,
    CONCAT(j.salary_start, ' - ', j.salary_end) as job_salary,
    CONCAT(j.start_date, ' - ', j.end_date) as job_date,
    CONCAT(j.time_start, ' - ', j.time_end) as job_time
from
    map_user_jobs muj
left join users u on
    u.id = muj.user_id
left join jobs j on
    j.id = muj.job_id
left join companies c on
    c.id = j.company_id
left join job_types jt on
    jt.id = j.job_type_id
where
        muj.user_id = ?
    `

	// รันคำสั่ง SQL พร้อมกับ user_id
	if err := utils.DB.Raw(query, userID).Scan(&results).Error; err != nil {
		// ส่ง slice ว่างที่สร้างด้วย make ซึ่งไม่ใช่ nil กลับไป
		return make([]models.MatchUserJobResponse, 0), nil
	}

	// ส่ง results กลับไป (จะเป็น empty slice ถ้าไม่พบข้อมูล)
	return results, nil
}

func ValidateMapUserJob(mapping *users.MapUserJob) (int64, error) {
	// Check if user already has 5 or more map_user_jobs
	var count int64
	err := utils.DB.Model(&users.MapUserJob{}).Where("user_id = ?", mapping.UserID).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func ValidateMapUserJobDuplicate(mapping *users.MapUserJob) (int64, error) {
	// Check if user already has 5 or more map_user_jobs
	var count int64
	err := utils.DB.Model(&users.MapUserJob{}).Where("user_id = ? AND job_id = ?", mapping.UserID, mapping.JobID).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func InsertMapUserJob(mapping *users.MapUserJob) (*users.MapUserJob, error) {
	if mapping.UserID == uuid.Nil || mapping.JobID == uuid.Nil {
		return nil, errors.New("UserID and JobID must be provided")
	}

	var existingMapping users.MapUserJob
	result := utils.DB.Where("user_id = ? AND job_id = ?", mapping.UserID, mapping.JobID).First(&existingMapping)
	if result.Error == nil {
		return &existingMapping, ErrMappingExists
	} else if result.Error != gorm.ErrRecordNotFound {
		return nil, result.Error
	}

	mapping.ID = uuid.New()
	mapping.CreatedAt = time.Now()

	if err := utils.DB.Create(mapping).Error; err != nil {
		return nil, err
	}

	return mapping, nil
}
