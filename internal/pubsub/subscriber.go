package pubsub

import (
	"cloud.google.com/go/pubsub"
	"context"
	"encoding/json"
	_"time"
	"log"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/models/domain"
)

type Subscriber interface {
	StartListening(ctx context.Context, handler func(context.Context, domain.Event) error) error
}

type subscriber struct {
	client        *pubsub.Client
	subscription  *pubsub.Subscription
}

func NewEventSubscriber(client *pubsub.Client, sub *pubsub.Subscription) *subscriber {
	return &subscriber{
		client:       client,
		subscription: sub,
	}
}

func (s *subscriber) StartListening(ctx context.Context, handler func(context.Context, domain.Event) error) error {
    s.subscription.ReceiveSettings.MaxOutstandingMessages = 30
    s.subscription.ReceiveSettings.NumGoroutines = 5

    return s.subscription.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
        var event domain.Event
        if err := json.Unmarshal(msg.Data, &event); err != nil {
            log.Printf("Failed to unmarshal message: %v", err)
            msg.Nack()
            return
        }

        err := handler(ctx, event)
        if err == nil {
            msg.Ack()
            return
        }

        log.Printf("Handler failed: %v. Nacking message so it will be retried by Pub/Sub.", err)
        msg.Nack()
    })
}
