package pubsub

import (
    "context"
    "fmt"

	"cloud.google.com/go/pubsub"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PubSubSetup struct {
	Client     *pubsub.Client
	Topic      *pubsub.Topic
	Subscriber *pubsub.Subscription
}


func InitPubSub(ctx context.Context, projectId, topicName, subName string) (*PubSubSetup, error) {
	client, err := pubsub.NewClient(ctx, projectId)
    if err != nil {
        return nil, fmt.Errorf("pubsub.NewClient: %v", err)
    }
 
    topic, err := client.CreateTopic(ctx, topicName)
    if err != nil {
		if status.Code(err) == codes.AlreadyExists {
			topic = client.Topic(topicName)
		} else {
			return nil, fmt.Errorf("topic creation failed: %v", err)
		}
	}

    sub, err := client.CreateSubscription(ctx, subName,
        pubsub.SubscriptionConfig{Topic: topic})
	if err != nil {
		if status.Code(err) == codes.AlreadyExists {
			sub = client.Subscription(subName)
		} else {
			return nil, fmt.Errorf("subscribtion creation failed: %v", err)
		}
	}

	return &PubSubSetup{
		Client:     client,
		Topic:      topic,
		Subscriber: sub,
	}, nil
}

func (ps *PubSubSetup) Close() {
	if ps != nil && ps.Client != nil {
		_ = ps.Client.Close()
	}
}
