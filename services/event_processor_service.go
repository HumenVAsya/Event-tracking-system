package services

import (
	"context"
	"log"


	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	firestoreRepo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/firestore"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/pubsub"
)

type EventProcessingService interface {
	Start(ctx context.Context) error
}

type eventProcessorService struct {
	eventRepo       firestoreRepo.EventRepository
	eventSubscriber pubsub.Subscriber
}

func NewEventProcessorService(eventRepo firestoreRepo.EventRepository, sub pubsub.Subscriber) *eventProcessorService {
	return &eventProcessorService{
		eventRepo:   eventRepo,
		eventSubscriber: sub,
	}
}

func (ep *eventProcessorService) storeEvent(ctx context.Context, event domain.Event) error {
	err := ep.eventRepo.Insert(ctx, &event)
	if err != nil {
		log.Printf("Failed to store event: %v", err)
		return err
	}
	return nil
}

func (ep *eventProcessorService) Start(ctx context.Context) error {	
	return ep.eventSubscriber.StartListening(ctx, ep.storeEvent)
}
