package utils

import "time"

// TodayDate returns the current date (year, month, day) with zeroed time
func TodayDate() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}
