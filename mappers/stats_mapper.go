package mappers

import (
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
)

func MapGetStatsRequestToStatsFilters(req *dto.GetStatsRequest) *domain.StatsFilters {
	return &domain.StatsFilters{
		ProjectID: req.ProjectID,
		From:	   req.From,
		To:   	   req.To,
		EventName: req.EventName,
	}
}

func MapStatsEntryToStatsEntryResponse(entry *domain.StatsEntry) *dto.StatsEntryResponse {
	return &dto.StatsEntryResponse{
		EventName: entry.EventName,
		Count:     entry.Count,
	}
}
