package services

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/mappers"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	errorResponse "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	mongoRepo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/mongo"
)

type StatsService interface {
	GetStats(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error)
}

type statsService struct {
	statsRepo    mongoRepo.StatsRepository
	cacheService StatsCacheService
	logger       logger.Interface
}

func NewStatsService(repo mongoRepo.StatsRepository, cache StatsCacheService, logger logger.Interface) StatsService {
	return &statsService{
		statsRepo:    repo,
		cacheService: cache,
		logger:       logger,
	}
}

func buildSearchKey(req *dto.GetStatsRequest) string {
	return fmt.Sprintf("%s/%s/%s", req.ProjectID, req.From.Format(time.RFC3339), req.To.Format(time.RFC3339))
}

func (s *statsService) GetStats(ctx context.Context, req *dto.GetStatsRequest) (*dto.StatsResponse, error) {
	if req.ProjectID == "" {
		return nil, errorResponse.ErrInvalidProjectID
	}

	hasTimestamps := req.From != nil && req.To != nil
	hasName := req.EventName != ""

	var key string

	if hasTimestamps {
		if req.To.After(time.Now()) {
			s.logger.Error(ctx, "timestamp in future", "projectID", req.ProjectID, "to", req.To)
			return nil, errorResponse.ErrTimestampInFuture
		}

		key = buildSearchKey(req)

		if res, ok := s.cacheService.GetStats(ctx, key); ok {
			s.logger.Debug(ctx, "cache hit for stats", "key", key)
			return &res, nil
		}
	}

	var events []domain.Event
	var err error

	if hasTimestamps || hasName {
		events, err = s.statsRepo.GetEventsWithFilters(ctx, req.ProjectID, req.From, req.To, req.EventName)
	} else {
		events, err = s.statsRepo.GetEventsByProjectID(ctx, req.ProjectID)
	}

	if err != nil {
		s.logger.Error(ctx, "failed to get events", "error", err, "projectID", req.ProjectID)
		return nil, err
	}

	entries := s.processEventsToStats(events)

	statsEntryResponses := make([]dto.StatsEntryResponse, 0, len(entries))
	totalCount := 0
	for _, entry := range entries {
		statsEntryResponses = append(statsEntryResponses, *mappers.MapStatsEntryToStatsEntryResponse(&entry))
		totalCount += entry.Count
	}

	res := dto.StatsResponse{
		Total:   totalCount,
		Entries: statsEntryResponses,
	}

	if hasTimestamps {
		err = s.cacheService.CacheStats(ctx, key, res)

		if err != nil {
			s.logger.Error(ctx, "failed to cache stats", "error", err, "stats", res)
		}
	}

	s.logger.Debug(ctx, "stats retrieved", "projectID", req.ProjectID, "totalCount", totalCount)
	return &res, nil
}

func (s *statsService) processEventsToStats(events []domain.Event) []domain.StatsEntry {
	if len(events) == 0 {
		return []domain.StatsEntry{}
	}

	statsMap := make(map[string]*domain.StatsEntry)

	var eventName string
	var key string
	for _, event := range events {
		key = event.Name
		eventName = event.Name

		if entry, exists := statsMap[key]; exists {
			entry.Count++
		} else {
			statsMap[key] = &domain.StatsEntry{
				EventName: eventName,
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
