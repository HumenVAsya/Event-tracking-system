package events

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Event struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string        `json:"name"`
	Timestamp time.Time     `json:"timestamp"`
}

type CreateEventRequest struct {
	Name      string    `json:"name"`
	Timestamp time.Time `json:"timestamp"`
}

type EventResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Timestamp time.Time `json:"timestamp"`
}

func (e *Event) ToResponse() EventResponse {
	return EventResponse{
		ID:        e.ID.Hex(),
		Name:      e.Name,
		Timestamp: e.Timestamp,
	}
}