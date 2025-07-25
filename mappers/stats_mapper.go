package mappers

import (
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
)

func MapGetStatsRequestToStatsFilters(req *dto.GetStatsRequest) *domain.StatsFilters {
	return &domain.StatsFilters{
		ProjectID: req.ProjectID,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		EventName: req.EventName,
		GroupBy:   req.GroupBy,
		Limit:     req.Limit,
		Offset:    req.Offset,
	}
}

func MapStatsEntryToStatsEntryResponse(entry *domain.StatsEntry) *dto.StatsEntryResponse {
	return &dto.StatsEntryResponse{
		ProjectID: entry.ProjectID,
		EventName: entry.EventName,
		Period:    entry.Period,
		Count:     entry.Count,
	}
}
