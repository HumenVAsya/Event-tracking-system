package dto

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"time"
)

type EventResponse struct {
	ID         bson.ObjectID          `bson:"_id,omitempty" json:"id"`
	Name       string                 `bson:"event_name"`
	Timestamp  time.Time              `bson:"timestamp"`
	ProjectId  string                 `bson:"project_id" json:"project_id"`
	Properties map[string]interface{} `bson:"properties,omitempty"`
}

type CreateEventRequest struct {
	Name       string                 `json:"event_name"`
	Timestamp  time.Time              `json:"timestamp"`
	ProjectId  string                 `json:"project_id,omitempty"`
	Properties map[string]interface{} `json:"properties,omitempty"`
}

type EventCreateResponse struct {
	ID         bson.ObjectID `json:"id"`
	RecordedAt time.Time     `json:"recorded_at"`
}
