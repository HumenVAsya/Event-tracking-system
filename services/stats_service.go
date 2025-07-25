package services

import (
	"context"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/mappers"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	errorResponse "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"time"

	mongoRepo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/mongo"
)

type StatsService interface {
	GetStats(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error)
}

type statsService struct {
	statsRepo mongoRepo.StatsRepository
}

func NewStatsService(repo mongoRepo.StatsRepository) StatsService {
	return &statsService{
		statsRepo: repo,
	}
}

func (s *statsService) GetStats(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
	if req.ProjectID == "" {
		return nil, errorResponse.ErrInvalidProjectID
	}

	// Get events based on filters
	var events []domain.Event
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

	entries := s.processEventsToStats(events, mappers.MapGetStatsRequestToStatsFilters(req))

	statsEntryResponses := make([]dto.StatsEntryResponse, 0, len(entries))
	for _, entry := range entries {
		statsEntryResponses = append(statsEntryResponses, *mappers.MapStatsEntryToStatsEntryResponse(&entry))
	}

	totalCount := 0

	for _, entry := range entries {
		totalCount += entry.Count
	}

	if req.GroupBy == "" {
		return &dto.StatsResponse{
			Total:   totalCount,
			Entries: statsEntryResponses,
		}, nil
	}

	numEntries := len(entries)

	start := req.Offset
	if start >= numEntries {
		return &dto.StatsResponse{
			Total:   totalCount,
			Entries: []dto.StatsEntryResponse{},
		}, nil
	}

	end := start + req.Limit
	if end > numEntries {
		end = numEntries
	}

	return &dto.StatsResponse{
		Total:   totalCount,
		Entries: statsEntryResponses[start:end],
	}, nil
}

func (s *statsService) processEventsToStats(events []domain.Event, req *domain.StatsFilters) []domain.StatsEntry {
	if req.GroupBy == "" {
		if len(events) == 0 {
			return []domain.StatsEntry{}
		}

		var eventNamePtr *string
		if req.EventName != "" {
			eventNamePtr = &req.EventName
		} else {
			eventNamePtr = nil
		}
		return []domain.StatsEntry{
			{
				ProjectID: req.ProjectID,
				EventName: eventNamePtr,
				Period:    time.Now(),
				Count:     len(events),
			},
		}
	}

	statsMap := make(map[string]*domain.StatsEntry)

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
			statsMap[key] = &domain.StatsEntry{
				ProjectID: req.ProjectID,
				EventName: eventName,
				Period:    period,
				Count:     1,
			}
		}
	}

	entries := make([]domain.StatsEntry, 0, len(statsMap))
	for _, entry := range statsMap {
		entries = append(entries, *entry)
	}

	return entries
}
