package services

import (
	"context"
	"errors"
	"time"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories"
)

var (
	ErrProjectNotFound  = errors.New("project not found")
	ErrInvalidProjectID = errors.New("invalid project ID format")
)

type StatsService interface {
	GetStats(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error)
}

type statsService struct {
	statsRepo repositories.StatsRepository
}

// NewStatsService creates a new stats service instance
func NewStatsService(repo repositories.StatsRepository) StatsService {
	return &statsService{
		statsRepo: repo,
	}
}

func (s *statsService) GetStats(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error) {
	// Validate project ID format (assuming UUID)
	if req.ProjectID == "" {
		return nil, ErrInvalidProjectID
	}

	// Get events based on filters
	var events []*models.Event
	var err error

	if req.StartTime != nil || req.EndTime != nil || req.EventName != "" {
		events, err = s.statsRepo.GetEventsWithFilters(ctx, req.ProjectID, req.StartTime, req.EndTime, req.EventName)
	} else {
		events, err = s.statsRepo.GetEventsByProjectID(ctx, req.ProjectID)
	}

	if err != nil {
		// You might want to check if this is a "project not found" error
		// This depends on your repository implementation
		return nil, err
	}

	// Process events into stats entries
	entries := s.processEventsToStats(events, req)

	// Apply pagination to entries
	totalEntries := len(entries)
	start := req.Offset
	if start >= totalEntries {
		return &models.StatsResponse{
			Total:   totalEntries,
			Entries: []models.StatsEntry{},
		}, nil
	}

	end := start + req.Limit
	if end > totalEntries {
		end = totalEntries
	}

	return &models.StatsResponse{
		Total:   totalEntries,
		Entries: entries[start:end],
	}, nil
}

func (s *statsService) processEventsToStats(events []*models.Event, req *models.GetStatsRequest) []models.StatsEntry {
	if req.GroupBy == "" {
		// No grouping - just count all events
		if len(events) == 0 {
			return []models.StatsEntry{}
		}
		
		return []models.StatsEntry{
			{
				ProjectID: req.ProjectID,
				EventName: req.EventName, // Will be empty string if not filtered
				Period:    time.Now(),    // You might want to use a different time
				Count:     len(events),
			},
		}
	}

	// Group by event_type or date
	statsMap := make(map[string]*models.StatsEntry)

	for _, event := range events {
		var key string
		var period time.Time
		var eventName string

		switch req.GroupBy {
		case "event_type":
			key = event.Name // Using event.Name 
			eventName = event.Name
			period = event.Timestamp // Using actual event timestamp
		case "date":
			// Group by date using event Timestamp
			eventDate := event.Timestamp.Truncate(24 * time.Hour) // Group by day
			key = eventDate.Format("2006-01-02")
			period = eventDate
			eventName = event.Name
		default:
			continue
		}

		if entry, exists := statsMap[key]; exists {
			entry.Count++
		} else {
			statsMap[key] = &models.StatsEntry{
				ProjectID: req.ProjectID,
				EventName: eventName,
				Period:    period,
				Count:     1,
			}
		}
	}

	// Convert map to slice
	entries := make([]models.StatsEntry, 0, len(statsMap))
	for _, entry := range statsMap {
		entries = append(entries, *entry)
	}

	return entries
}