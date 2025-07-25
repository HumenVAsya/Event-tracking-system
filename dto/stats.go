package dto

import (
	"time"
)

type GetStatsRequest struct {
	ProjectID string     `json:"project_id"`
	StartTime *time.Time `json:"start_time,omitempty"`
	EndTime   *time.Time `json:"end_time,omitempty"`
	EventName string     `json:"event_name,omitempty"`
	GroupBy   string     `json:"group_by,omitempty"`
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
}

type StatsEntryResponse struct {
	ProjectID string    `json:"project_id"`
	EventName *string   `json:"event_name,omitempty"`
	Period    time.Time `json:"period"`
	Count     int       `json:"count"`
}

type StatsResponse struct {
	Total   int                  `json:"total"`
	Entries []StatsEntryResponse `json:"entries"`
}
