package domain

import (
	"time"
)

type StatsFilters struct {
	ProjectID string     `json:"project_id"`
	From	  *time.Time `json:"from,omitempty"`
	To		  *time.Time `json:"to,omitempty"`
	EventName string     `json:"event_name,omitempty"`
}

type StatsEntry struct {
	EventName string   `json:"event_name"`
	Count     int       `json:"count"`
}

type StatsResponse struct {
	Total   int          `json:"total"`
	Entries []StatsEntry `json:"entries"`
}
