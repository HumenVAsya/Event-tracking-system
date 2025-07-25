package services

import (
	"context"
	"log"
	"strings"
	"time"

	error2 "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	mongoRepo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/mongo"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type EventService interface {
	CreateEvent(ctx context.Context, req *models.CreateEventRequest) (*models.EventCreateResponse, error)
	GetAllEvents(ctx context.Context) ([]models.Event, error)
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

func (s *eventService) CreateEvent(ctx context.Context, req *models.CreateEventRequest) (*models.EventCreateResponse, error) {

	if strings.TrimSpace(req.Name) == "" {
		return nil, error2.ErrEventNameRequired
	}

	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now()
	} else {
		now := time.Now()
		if req.Timestamp.After(now.Add(5 * time.Minute)) {
			return nil, error2.ErrTimestampInFuture
		}
		if req.Timestamp.Before(now.AddDate(-10, 0, 0)) {
			return nil, error2.ErrTimestampTooOld
		}
	}

	if len(req.Properties) > 100 {
		return nil, error2.ErrTooManyProperties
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

func (s *eventService) GetAllEvents(ctx context.Context) ([]models.Event, error) {
	events, err := s.eventRepo.GetAll(ctx)
	if err != nil {
		log.Printf("Error fetching events: %v", err)
		return nil, err
	}

	responses := make([]models.Event, len(events))
	for i, evt := range events {
		responses[i] = evt.ToResponse()
	}

	return responses, nil
}

func (s *eventService) DeleteEvent(ctx context.Context, id string) error {
	err := s.eventRepo.Delete(ctx, id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return error2.ErrEventNotFound
		}
		return err
	}
	return nil
}
