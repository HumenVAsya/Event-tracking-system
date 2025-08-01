package services

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/mappers"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/postgres"
	"strings"
	"time"

	errorResponse "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	// mongoRepo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/mongo"
	firestoreRepo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/firestore"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/pubsub"
)

type EventService interface {
	CreateEvent(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error)
	GetAllEvents(ctx context.Context, limit, offset int64) ([]dto.EventResponse, error)
	DeleteEvent(ctx context.Context, id string) error
}

type eventService struct {
	eventRepo   firestoreRepo.EventRepository
	projectRepo postgres.ProjectRepository
	eventPublisher pubsub.EventPublisher	
	logger      logger.Interface
}

func NewEventService(eventRepo firestoreRepo.EventRepository, projectRepo postgres.ProjectRepository, publisher pubsub.EventPublisher, log logger.Interface) EventService {
	return &eventService{
		eventRepo:   eventRepo,
		projectRepo: projectRepo,
		logger:      log,
		eventPublisher: publisher,
	}
}

func (s *eventService) CreateEvent(ctx context.Context, req *dto.CreateEventRequest) (*dto.EventCreateResponse, error) {

	if strings.TrimSpace(req.Name) == "" {
		s.logger.Error(ctx, "event name is required", "request", req)
		return nil, errorResponse.ErrEventNameRequired
	}

	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now()
	} else {
		now := time.Now()
		if req.Timestamp.After(now.Add(5 * time.Minute)) {
			s.logger.Error(ctx, "timestamp is in the future", "request", req)
			return nil, errorResponse.ErrTimestampInFuture
		}
		if req.Timestamp.Before(now.AddDate(-10, 0, 0)) {
			s.logger.Error(ctx, "timestamp is too old", "request", req)
			return nil, errorResponse.ErrTimestampTooOld
		}
	}

	if len(req.Properties) > 100 {
		s.logger.Error(ctx, "too many properties in event", "request", req)
		return nil, errorResponse.ErrTooManyProperties
	}

	projectId, err := uuid.Parse(req.ProjectId)
	if err != nil {
		s.logger.Error(ctx, "invalid project ID format", "projectId", req.ProjectId, "error", err)
		return nil, errorResponse.ErrInvalidProjectID
	}

	exists, err := s.projectRepo.Exists(ctx, projectId)

	if err != nil {
		return nil, err
	}

	if !exists {
		s.logger.Error(ctx, "project not found", "projectId", req.ProjectId)
		return nil, errorResponse.ErrProjectNotFound
	}

	evt := mappers.MapCreateEventRequestToDomain(req)

	_, err = s.eventPublisher.PublishEvent(ctx, *evt)
	if err != nil {
		s.logger.Error(ctx, "failed to publish event", "error", err, "event", evt)
		return nil, err
	}

	s.logger.Debug(ctx, "event created successfully", "eventId", evt.ID, "projectId", req.ProjectId)
	return mappers.MapDomainEventToCreateEventResponse(evt), nil
}

func (s *eventService) GetAllEvents(ctx context.Context, limit, offset int64) ([]dto.EventResponse, error) {
	events, err := s.eventRepo.GetAll(ctx, limit, offset)
	if err != nil {
		s.logger.Error(ctx, "failed to get all events", "error", err)
		return nil, err
	}

	responses := make([]dto.EventResponse, len(events))
	for i, evt := range events {
		responses[i] = mappers.MapDomainEventToEventResponse(&evt)
	}

	s.logger.Debug(ctx, "fetched all events", "count", len(responses))
	return responses, nil
}

func (s *eventService) DeleteEvent(ctx context.Context, id string) error {
	err := s.eventRepo.Delete(ctx, id)
	if err != nil {
		s.logger.Error(ctx, "failed to delete event", "id", id, "error", err)
		if errors.Is(err, errorResponse.ErrNoDocuments) {
			return errorResponse.ErrEventNotFound
		}
		return err
	}
	s.logger.Debug(ctx, "event deleted successfully", "id", id)
	return nil
}
