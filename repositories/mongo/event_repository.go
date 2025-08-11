package mongo

import (
	"context"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	errorResponse "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/error"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type EventRepository interface {
	Insert(ctx context.Context, event *domain.Event) error
	GetAll(ctx context.Context, limit, offset int64) ([]domain.Event, error)
	Delete(ctx context.Context, id string) error
}

type Collection interface {
	InsertOne(ctx context.Context, doc interface{},
		opts ...options.Lister[options.InsertOneOptions]) (*mongo.InsertOneResult, error)
	Find(ctx context.Context, filter interface{},
		opts ...options.Lister[options.FindOptions]) (*mongo.Cursor, error)
	DeleteOne(ctx context.Context, filter interface{},
		opts ...options.Lister[options.DeleteOneOptions]) (*mongo.DeleteResult, error)
}

type mongoEventRepo struct {
	collection Collection
	logger     logger.Interface
}

func NewMongoEventRepository(MDB *mongo.Database, l logger.Interface) EventRepository {
	return &mongoEventRepo{
		collection: MDB.Collection(constants.EventsCollectionName),
		logger:     l,
	}
}

func (r *mongoEventRepo) Insert(ctx context.Context, event *domain.Event) error {
	if event.ID.IsZero() {
		event.ID = bson.NewObjectID()
	}

	_, err := r.collection.InsertOne(ctx, event)
	if err != nil {
		r.logger.Error(ctx, "error inserting event into database", "err", err)
		return err
	}

	r.logger.Debug(ctx, "event inserted into database", "id", event.ID.Hex())
	return err
}

func (r *mongoEventRepo) GetAll(ctx context.Context, limit, offset int64) ([]domain.Event, error) {
	opts := options.Find().SetLimit(limit).SetSkip(offset)
	cursor, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := cursor.Close(ctx); err != nil {
			r.logger.Error(ctx, "error closing cursor", "error", err)
		}
	}()

	var events []domain.Event
	for cursor.Next(ctx) {
		var evt domain.Event
		if err := cursor.Decode(&evt); err != nil {
			r.logger.Error(ctx, "error decoding event", "error", err)
			return nil, err
		}
		events = append(events, evt)
	}

	r.logger.Debug(ctx, "events retrieved from database", "count", len(events))
	return events, nil
}

func (r *mongoEventRepo) Delete(ctx context.Context, id string) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		r.logger.Error(ctx, "invalid event ID format", "id", id, "error", err)
		return err
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		r.logger.Error(ctx, "error deleting event from database", "id", id, "error", err)
		return err
	}

	if result.DeletedCount == 0 {
		r.logger.Error(ctx, "no event found to delete", "id", id)
		return errorResponse.ErrNoDocuments
	}

	r.logger.Debug(ctx, "event deleted from database", "id", id)
	return nil
}
