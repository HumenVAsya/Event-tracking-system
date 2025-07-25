package mongo

import (
	"context"
	"time"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type StatsRepository interface {
	GetEventsByProjectID(ctx context.Context, projectID string) ([]*models.Event, error)
	GetEventsWithFilters(ctx context.Context, projectID string, startTime, endTime *time.Time, eventName string) ([]*models.Event, error)
}

type mongoEventStatsRepo struct {
	collection *mongo.Collection
	logger     logger.Interface
}

func NewMongoEventStatsRepository(MDB *mongo.Database, l logger.Interface) StatsRepository {
	return &mongoEventStatsRepo{
		collection: MDB.Collection(eventsCollectionName),
		logger:     l,
	}
}

func (r *mongoEventStatsRepo) GetEventsByProjectID(ctx context.Context, projectID string) ([]*models.Event, error) {
	filter := bson.M{"project_id": projectID}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		r.logger.Error("failed to get events by project ID", "projectID", projectID, "error", err)
		return nil, err
	}
	defer func() {
		if err := cursor.Close(ctx); err != nil {
			r.logger.Error("failed to close cursor", "error", err)
		}
	}()

	var events []*models.Event
	for cursor.Next(ctx) {
		var evt models.Event
		if err := cursor.Decode(&evt); err != nil {
			r.logger.Error("failed to decode event", "error", err)
			return nil, err
		}

		events = append(events, &evt)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	r.logger.Debug("events retrieved by project ID", "projectID", projectID, "count", len(events))
	return events, nil
}

func (r *mongoEventStatsRepo) GetEventsWithFilters(ctx context.Context, projectID string, startTime, endTime *time.Time, eventName string) ([]*models.Event, error) {
	filter := bson.M{"project_id": projectID}

	// Додати фільтр по часу
	if startTime != nil || endTime != nil {
		timeFilter := bson.M{}
		if startTime != nil {
			timeFilter["$gte"] = *startTime
		}
		if endTime != nil {
			timeFilter["$lte"] = *endTime
		}
		filter["timestamp"] = timeFilter
	}

	if eventName != "" {
		filter["event_name"] = eventName
	}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		r.logger.Error("failed to get events with filters", "projectID", projectID, "error", err)
		return nil, err
	}
	defer func() {
		if err := cursor.Close(ctx); err != nil {
			r.logger.Error("failed to close cursor", "error", err)
		}
	}()

	var events []*models.Event
	for cursor.Next(ctx) {
		var evt models.Event
		if err := cursor.Decode(&evt); err != nil {
			r.logger.Error("failed to decode event", "error", err)
			return nil, err
		}
		events = append(events, &evt)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	r.logger.Debug("events retrieved with filters", "projectID", projectID, "count", len(events))
	return events, nil
}
