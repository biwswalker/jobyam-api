package models

import "job-connect-api/entity/logs"

type CreateLogRequest struct {
	Username     string       `json:"username" binding:"required"`
	ActionType   string       `json:"actionType" binding:"required"`
	ActionDetail string       `json:"actionDetail"`
	IPAddress    string       `json:"ipAddress"`
	Status       logs.LogStatus `json:"status"`
}

type UpdateLogRequest struct {
	ActionDetail string        `json:"actionDetail"`
	Status       logs.LogStatus `json:"status"`
}
