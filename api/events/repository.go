package events

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type EventRepository interface {
	Insert(ctx context.Context, event *Event) error
	GetAll(ctx context.Context) ([]*Event, error)
	Delete(ctx context.Context, id string) error
}

type eventRepo struct {
	collection *mongo.Collection
}

func NewEventRepository(MDB *mongo.Database) EventRepository {
	return &eventRepo{
		collection: MDB.Collection("events"),
	}
}

func (r *eventRepo) Insert(ctx context.Context, event *Event) error {
	if event.ID.IsZero() {
		event.ID = bson.NewObjectID()
	}

	_, err := r.collection.InsertOne(ctx, event)
	return err
}

func (r *eventRepo) GetAll(ctx context.Context) ([]*Event, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var events []*Event
	for cursor.Next(ctx) {
		var evt Event
		if err := cursor.Decode(&evt); err != nil {
			return nil, err
		}
		events = append(events, &evt)
	}

	return events, nil
}

func (r *eventRepo) Delete(ctx context.Context, id string) error {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

