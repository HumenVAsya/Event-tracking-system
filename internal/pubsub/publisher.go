package pubsub

import (
	"context"
	"encoding/json"
	"fmt"
	
	cloudpubsub "cloud.google.com/go/pubsub"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
)

type EventPublisher interface {
	PublishEvent(ctx context.Context, event domain.Event) (string, error)
}

type eventPublisher struct {
	client	*cloudpubsub.Client
	topic	*cloudpubsub.Topic
}

func NewEventPublisher(client *cloudpubsub.Client, topic *cloudpubsub.Topic) *eventPublisher {
	
	return &eventPublisher{
		client: client,
		topic: 	topic,
	}
}

func (ep *eventPublisher) PublishEvent(ctx context.Context, event domain.Event) (string, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return "", fmt.Errorf("failed to marshal event: %w", err)
	}

	ep.topic.Publish(ctx, &cloudpubsub.Message{
		Data: data,
	})

	return "deu", nil
}
