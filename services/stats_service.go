package services

import (
	"context"
	"errors"
	"fmt"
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

func NewStatsService(repo repositories.StatsRepository) StatsService {
	return &statsService{
		statsRepo: repo,
	}
}

func (s *statsService) GetStats(ctx context.Context, req *models.GetStatsRequest) (*models.StatsResponse, error) {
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

	fmt.Println("Retrieved Events inside service:", events)

	entries := s.processEventsToStats(events, req)

	fmt.Println("Processed Stats Entries:", entries)

	totalCount := 0

	for _, entry := range entries {
		totalCount += entry.Count
	}

	if req.GroupBy == "" {
		return &models.StatsResponse{
			Total:   totalCount,
			Entries: entries,
		}, nil
	}

	numEntries := len(entries)

	start := req.Offset
	if start >= numEntries {
		return &models.StatsResponse{
			Total:   totalCount,
			Entries: []models.StatsEntry{},
		}, nil
	}

	end := start + req.Limit
	if end > numEntries {
		end = numEntries
	}

	return &models.StatsResponse{
		Total:   totalCount,
		Entries: entries[start:end],
	}, nil
}

func (s *statsService) processEventsToStats(events []*models.Event, req *models.GetStatsRequest) []models.StatsEntry {
	if req.GroupBy == "" {
		if len(events) == 0 {
			return []models.StatsEntry{}
		}

		var eventNamePtr *string
		if req.EventName != "" {
			eventNamePtr = &req.EventName
		} else {
			eventNamePtr = nil
		}
		return []models.StatsEntry{
			{
				ProjectID: req.ProjectID,
				EventName: eventNamePtr,
				Period:    time.Now(),
				Count:     len(events),
			},
		}
	}

	statsMap := make(map[string]*models.StatsEntry)

	for _, event := range events {
		var key string
		var period time.Time
		var eventName *string

		switch req.GroupBy {
		case "event_type":
			key = event.Name
			eventName = &event.Name
			period = event.Timestamp
		case "date":
			eventDate := event.Timestamp.Truncate(24 * time.Hour)
			key = eventDate.Format("2006-01-02")
			period = eventDate
			eventName = &event.Name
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

	entries := make([]models.StatsEntry, 0, len(statsMap))
	for _, entry := range statsMap {
		entries = append(entries, *entry)
	}

	return entries
}
