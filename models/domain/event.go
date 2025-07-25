package domain

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"time"
)

type Event struct {
	ID         bson.ObjectID          `bson:"_id,omitempty" json:"id"`
	Name       string                 `bson:"event_name"`
	Timestamp  time.Time              `bson:"timestamp"`
	ProjectId  string                 `bson:"project_id" json:"project_id"`
	Properties map[string]interface{} `bson:"properties,omitempty"`
}
