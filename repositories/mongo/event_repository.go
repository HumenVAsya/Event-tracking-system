package mongo

import (
	"context"
	"log"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type mongoEventRepo struct {
	collection *mongo.Collection
}

func NewMongoEventRepository(MDB *mongo.Database) repositories.EventRepository {
	return &mongoEventRepo{
		collection: MDB.Collection("events"),
	}
}

func (r *mongoEventRepo) Insert(ctx context.Context, event *models.Event) error {
	if event.ID.IsZero() {
		event.ID = bson.NewObjectID()
	}

	_, err := r.collection.InsertOne(ctx, event)
	return err
}

func (r *mongoEventRepo) GetAll(ctx context.Context) ([]*models.Event, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer func(){
		if err := cursor.Close(ctx); err != nil {
			log.Printf("Failed to close cursor: %v", err)
		}
	}()

	var events []*models.Event
	for cursor.Next(ctx) {
		var evt models.Event
		if err := cursor.Decode(&evt); err != nil {
			return nil, err
		}
		events = append(events, &evt)
	}

	return events, nil
}

func (r *mongoEventRepo) Delete(ctx context.Context, id string) error {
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
