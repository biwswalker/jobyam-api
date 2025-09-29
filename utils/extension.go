package utils

import (
	"encoding/json"
	"job-connect-api/models"

	"github.com/google/uuid"
)

// ExtractIDs extracts the IDs from a slice of structs that have an ID field.
func ExtractIDs(planMasters []models.PlanMaster) []uuid.UUID {
	ids := make([]uuid.UUID, len(planMasters))
	for i, planMaster := range planMasters {
		ids[i] = planMaster.ID
	}
	return ids
}

func BuildLogJSON(data map[string]string) string {
	jsonData, err := json.Marshal(data)
	if err != nil {
		errorData := map[string]string{
			"error":  "Failed to marshal log data",
			"detail": err.Error(),
		}
		fallback, _ := json.Marshal(errorData)
		return string(fallback)
	}
	return string(jsonData)
}

func BuildLogJSONAny(data map[string]interface{}) string {
	jsonData, err := json.Marshal(data)
	if err != nil {
		fallback := map[string]string{
			"error":  "Failed to marshal log data",
			"detail": err.Error(),
		}
		jsonError, _ := json.Marshal(fallback)
		return string(jsonError)
	}
	return string(jsonData)
}
