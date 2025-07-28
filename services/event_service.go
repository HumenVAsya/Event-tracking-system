package services

import (
	"context"
	"errors"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/mappers"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"log"
	"strings"
	"time"

	errorResponse "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	mongoRepo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/mongo"
)

type EventService interface {
	CreateEvent(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error)
	GetAllEvents(ctx context.Context, limit, offset int64) ([]dto.EventResponse, error)
	DeleteEvent(ctx context.Context, id string) error
}

type eventService struct {
	eventRepo mongoRepo.EventRepository
}

func NewEventService(eventRepo mongoRepo.EventRepository) EventService {
	return &eventService{
		eventRepo: eventRepo,
	}
}

func (s *eventService) CreateEvent(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error) {

	if strings.TrimSpace(req.Name) == "" {
		return nil, errorResponse.ErrEventNameRequired
	}

	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now()
	} else {
		now := time.Now()
		if req.Timestamp.After(now.Add(5 * time.Minute)) {
			return nil, errorResponse.ErrTimestampInFuture
		}
		if req.Timestamp.Before(now.AddDate(-10, 0, 0)) {
			return nil, errorResponse.ErrTimestampTooOld
		}
	}

	if len(req.Properties) > 100 {
		return nil, errorResponse.ErrTooManyProperties
	}

	evt := mappers.MapCreateEventRequestToDomain(req)

	if err := s.eventRepo.Insert(ctx, evt); err != nil {
		return nil, err
	}

	return mappers.MapDomainEventToCreateEventResponse(evt), nil
}

func (s *eventService) GetAllEvents(ctx context.Context, limit, offset int64) ([]dto.EventResponse, error) {
	opts := options.Find().SetLimit(limit).SetSkip(offset).SetSort(bson.M{"timestamp": -1})
	events, err := s.eventRepo.GetAll(ctx, opts)
	if err != nil {
		log.Printf("Error fetching events: %v", err)
		return nil, err
	}

	responses := make([]dto.EventResponse, len(events))
	for i, evt := range events {
		responses[i] = mappers.MapDomainEventToEventResponse(&evt)
	}

	return responses, nil
}

func (s *eventService) DeleteEvent(ctx context.Context, id string) error {
	err := s.eventRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, errorResponse.ErrNoDocuments) {
			return errorResponse.ErrEventNotFound
		}
		return err
	}
	return nil
}
