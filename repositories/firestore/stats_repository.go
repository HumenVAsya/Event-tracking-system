package firestore

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	"google.golang.org/api/iterator"
)

type StatsRepository interface {
	GetEventsByProjectID(ctx context.Context, projectID string) ([]domain.Event, error)
	GetEventsWithFilters(ctx context.Context, projectID string, startTime, endTime *time.Time, eventName string) ([]domain.Event, error)
}
type firestoreStatsRepo struct {
	client     *firestore.Client
	collection *firestore.CollectionRef
	logger     logger.Interface
}

func NewFirestoreStatsRepository(client *firestore.Client, logger logger.Interface) StatsRepository {
	return &firestoreStatsRepo{
		client:     client,
		collection: client.Collection(constants.EventsCollectionName),
		logger:     logger,
	}
}

func (f *firestoreStatsRepo) GetEventsByProjectID(ctx context.Context, projectID string) ([]domain.Event, error) {
	query := f.collection.Where("project_id", "==", projectID)

	iter := query.Documents(ctx)
	defer iter.Stop()

	var events []domain.Event
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			f.logger.Error("failed to iterate documents for GetEventsByProjectID", "projectID", projectID, "error", err)
			return nil, err
		}

		var evt domain.Event
		if err := doc.DataTo(&evt); err != nil {
			f.logger.Error("failed to decode event document", "documentID", doc.Ref.ID, "error", err)
			return nil, err
		}
		events = append(events, evt)
	}

	f.logger.Debug("events retrieved by project ID", "projectID", projectID, "count", len(events))
	return events, nil
}

func (f *firestoreStatsRepo) GetEventsWithFilters(ctx context.Context, projectID string, startTime *time.Time, endTime *time.Time, eventName string) ([]domain.Event, error) {
	query := f.collection.Where("project_id", "==", projectID)

	fmt.Println("Applying filters:", "startTime", startTime, "endTime", endTime, "eventName", eventName)

	if startTime != nil {
		query = query.Where("timestamp", ">=", *startTime)
	}
	if endTime != nil {
		query = query.Where("timestamp", "<=", *endTime)
	}
	if eventName != "" {
		query = query.Where("event_name", "==", eventName)
	}

	iter := query.Documents(ctx)
	defer iter.Stop()

	var events []domain.Event
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			f.logger.Error("failed to iterate documents for GetEventsWithFilters", "projectID", projectID, "error", err)
			return nil, err
		}

		var evt domain.Event
		if err := doc.DataTo(&evt); err != nil {
			f.logger.Error("failed to decode event document with filters", "documentID", doc.Ref.ID, "error", err)
			return nil, err
		}

		fmt.Printf("Retrieved event: %+v\n", evt)
		events = append(events, evt)
	}

	f.logger.Debug("events retrieved with filters", "projectID", projectID, "count", len(events))
	fmt.Printf("Retrieved %d events for project %s with filters: startTime=%v, endTime=%v, eventName=%s\n", len(events), projectID, startTime, endTime, eventName)
	return events, nil
}
