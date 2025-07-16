package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Event struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string        `json:"event_name"`
	Timestamp time.Time     `json:"timestamp"`
	ProjectId string        `json:"project_id,omitempty"`
	Properties map[string]interface{} `json:"properties,omitempty"`
}

type CreateEventRequest struct {
	Name      string    `json:"event_name"`
	Timestamp time.Time `json:"timestamp"`
	ProjectId string    `json:"project_id,omitempty"`
	Properties map[string]interface{} `json:"properties,omitempty"`
}

type EventResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"event_name"`
	Timestamp time.Time `json:"timestamp"`
	ProjectId string    `json:"project_id,omitempty"`
	Properties map[string]interface{} `json:"properties,omitempty"`
}

type EventCreateResponse struct {
	ID         bson.ObjectID `json:"id"`
	RecordedAt time.Time     `json:"recorded_at"`
}

func (e *Event) ToResponse() EventResponse {
	return EventResponse{
		ID:        e.ID.Hex(),
		Name:      e.Name,
		Timestamp: e.Timestamp,
		ProjectId: e.ProjectId,
		Properties: e.Properties,
	}
}