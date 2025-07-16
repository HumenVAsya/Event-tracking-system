package mongodb

import (
	"context"
	"log"
	"os"
	"sync"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var (
	clientInstance *mongo.Client
	clientOnce     sync.Once
)

// Singleton MongoDB client.
func GetClient(ctx context.Context) *mongo.Client {
	clientOnce.Do(func() {
		uri := os.Getenv("MONGODB_URI")
		if uri == "" {
			log.Fatal("MONGODB_URI not set")
		}

		var err error
		clientInstance, err = mongo.Connect(options.Client().ApplyURI(uri))
		if err != nil {
			log.Fatalf("Failed to connect to MongoDB: %v", err)
		}

		if err := clientInstance.Ping(ctx, readpref.Primary()); err != nil {
			log.Fatalf("Could not ping MongoDB: %v", err)
		}

		log.Println("Connected to MongoDB")
	})

	return clientInstance
}
