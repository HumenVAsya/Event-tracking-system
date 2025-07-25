package mappers

import (
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func MapDomainEventToEventResponse(event *domain.Event) dto.EventResponse {
	return dto.EventResponse{
		ID:         event.ID,
		Name:       event.Name,
		Timestamp:  event.Timestamp,
		ProjectId:  event.ProjectId,
		Properties: event.Properties,
	}
}

func MapCreateEventRequestToDomain(req *dto.CreateEventRequest) *domain.Event {
	return &domain.Event{
		ID:         bson.NewObjectID(),
		Name:       req.Name,
		Timestamp:  req.Timestamp,
		ProjectId:  req.ProjectId,
		Properties: req.Properties,
	}
}

func MapDomainEventToCreateEventResponse(event *domain.Event) *dto.EventCreateResponse {
	return &dto.EventCreateResponse{
		ID:         event.ID,
		RecordedAt: event.Timestamp,
	}
}
