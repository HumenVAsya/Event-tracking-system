package mongodb

import (
	"context"
	"os"
	"sync"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var (
	clientInstance *mongo.Client
	clientOnce     sync.Once
	log            logger.Interface
)

func SetLogger(l logger.Interface) {
	log = l
}

// Singleton MongoDB client.
func GetClient(ctx context.Context) *mongo.Client {
	clientOnce.Do(func() {
		uri := os.Getenv("MONGODB_URI")
		if uri == "" {
			log.Error("MONGODB_URI not set")
		}

		var err error
		clientInstance, err = mongo.Connect(options.Client().ApplyURI(uri))
		if err != nil {
			log.Error("Failed to connect to MongoDB: %v", err)
		}

		if err := clientInstance.Ping(ctx, readpref.Primary()); err != nil {
			log.Error("Could not ping MongoDB: %v", err)
		}

		log.Info("Connected to MongoDB")
	})

	return clientInstance
}
