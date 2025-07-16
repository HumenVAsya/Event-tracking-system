package services

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ErrEventNameRequired   = errors.New("event name is required")
	ErrTimestampInFuture   = errors.New("timestamp cannot be in the future")
	ErrTimestampTooOld     = errors.New("timestamp is too far in the past")
	ErrTooManyProperties   = errors.New("properties must contain no more than 100 fields")
	ErrEventNotFound       = errors.New("event not found")
)

type EventService interface {
	CreateEvent(ctx context.Context, req *models.CreateEventRequest) (*models.EventCreateResponse, error)
	GetAllEvents(ctx context.Context) ([]models.EventResponse, error)
	DeleteEvent(ctx context.Context, id string) error
}

type eventService struct {
	eventRepo repositories.EventRepository
}

func NewEventService(eventRepo repositories.EventRepository) EventService {
	return &eventService{
		eventRepo: eventRepo,
	}
}

func (s *eventService) CreateEvent(ctx context.Context, req *models.CreateEventRequest) (*models.EventCreateResponse, error) {

	if strings.TrimSpace(req.Name) == "" {
		return nil, ErrEventNameRequired
	}

	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now()
	} else {
		now := time.Now()
		if req.Timestamp.After(now.Add(5 * time.Minute)) {
			return nil, ErrTimestampInFuture
		}
		if req.Timestamp.Before(now.AddDate(-10, 0, 0)) {
			return nil, ErrTimestampTooOld
		}
	}

	if len(req.Properties) > 100 {
		return nil, ErrTooManyProperties
	}

	evt := &models.Event{
		ID:         bson.NewObjectID(),
		Name:       req.Name,
		Timestamp:  req.Timestamp,
		ProjectId:  req.ProjectId,
		Properties: req.Properties,
	}

	if err := s.eventRepo.Insert(ctx, evt); err != nil {
		return nil, err
	}

	return &models.EventCreateResponse{
		ID:         evt.ID,
		RecordedAt: time.Now(),
	}, nil
}

func (s *eventService) GetAllEvents(ctx context.Context) ([]models.EventResponse, error) {
	events, err := s.eventRepo.GetAll(ctx)
	if err != nil {
		log.Printf("Error fetching events: %v", err)
		return nil, err
	}

	responses := make([]models.EventResponse, len(events))
	for i, evt := range events {
		responses[i] = evt.ToResponse()
	}

	return responses, nil
}

func (s *eventService) DeleteEvent(ctx context.Context, id string) error {
	err := s.eventRepo.Delete(ctx, id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return ErrEventNotFound
		}
		return err
	}
	return nil
}