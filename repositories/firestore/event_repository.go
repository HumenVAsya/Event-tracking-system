package firestore

import (
	"context"

	"cloud.google.com/go/firestore"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
	"google.golang.org/api/iterator"
)

type EventRepository interface {
	Insert(ctx context.Context, event *domain.Event) error
	GetAll(ctx context.Context, limit, offset int64) ([]domain.Event, error)
	Delete(ctx context.Context, id string) error
}

type firestoreEventRepo struct {
	client     *firestore.Client
	collection *firestore.CollectionRef
	logger     logger.Interface
}

func NewFirestoreEventRepository(client *firestore.Client, l logger.Interface) EventRepository {
	return &firestoreEventRepo{
		client:     client,
		collection: client.Collection(constants.EventsCollectionName),
		logger:     l,
	}
}

func (r *firestoreEventRepo) Insert(ctx context.Context, event *domain.Event) error {
	_, err := r.collection.Doc(event.ID.Hex()).Set(ctx, event)
	if err != nil {
		r.logger.Error("Failed to insert event:", err)
		return err
	}
	return nil
}

func (r *firestoreEventRepo) GetAll(ctx context.Context, limit, offset int64) ([]domain.Event, error) {
	var events []domain.Event

	query := r.collection.Query

	if limit > 0 {
		query = query.Limit(int(limit))
	}

	if offset > 0 {
		query = query.Offset(int(offset))
	}

	iter := query.Documents(ctx)
	defer iter.Stop()

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			r.logger.Error("Failed to iterate through events:", err)
			return nil, err
		}
		var event domain.Event
		if err := doc.DataTo(&event); err != nil {
			r.logger.Error("Failed to convert document to event:", err)
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (r *firestoreEventRepo) Delete(ctx context.Context, id string) error {
	_, err := r.collection.Doc(id).Delete(ctx)
	if err != nil {
		r.logger.Error("Failed to delete event with ID:", id, err)
		return err
	}
	return nil
}
