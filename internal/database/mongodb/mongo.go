package mongodb

import (
	"context"
	"sync"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type MongoStorage struct {
	client *mongo.Client
	once   sync.Once
	log    logger.Interface
	uri    string
}

func NewMongoStorage(uri string, l logger.Interface) *MongoStorage {
	return &MongoStorage{
		uri: uri,
		log: l,
	}
}

func (s *MongoStorage) Client(ctx context.Context) (*mongo.Client, error) {
	var connectErr error
	s.once.Do(func() {
		if s.uri == "" {
			s.log.Error(ctx, "MONGODB_URI not set")
		}

		s.client, connectErr = mongo.Connect(options.Client().ApplyURI(s.uri))
		if connectErr != nil {
			s.log.Error(ctx, "Failed to connect to MongoDB: %v", connectErr)
			return
		}

		if err := s.client.Ping(ctx, readpref.Primary()); err != nil {
			s.log.Error(ctx, "Could not ping MongoDB: %v", err)
			connectErr = err
			return
		}

		s.log.Debug(ctx, "Connected to MongoDB")
	})

	return s.client, connectErr
}

// Singleton MongoDB client.
// func GetClient(ctx context.Context, uri string) *mongo.Client {
// 	clientOnce.Do(func() {
// 		if uri == "" {
// 			log.Error("MONGODB_URI not set")
// 		}

// 		var err error
// 		clientInstance, err = mongo.Connect(options.Client().ApplyURI(uri))
// 		if err != nil {
// 			log.Error("Failed to connect to MongoDB: %v", err)
// 		}

// 		if err := clientInstance.Ping(ctx, readpref.Primary()); err != nil {
// 			log.Error("Could not ping MongoDB: %v", err)
// 		}

// 		log.Info("Connected to MongoDB")
// 	})

// 	return clientInstance
// }
