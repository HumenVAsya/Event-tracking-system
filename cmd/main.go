package main

import (
	"context"
	"database/sql"
	"net/http"
	"os"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"

	"github.com/go-redis/redis/v8"
	_ "github.com/lib/pq"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/config"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	cache "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/cache/redis"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/firestoredb"

	// "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/mongodb"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/server"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/firestore"

	// "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/mongo"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/postgres"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
)

func main() {
	cfg := config.MustLoad()
	appLogger := logger.NewLogger(cfg.Env)

	ctx := context.Background()
	//  MongoDB setup
	// mongoClient, err := mongodb.NewMongoStorage(cfg.MongoDB.URI, appLogger).Client(ctx)
	// if err != nil {
	// 	appLogger.Error("Failed to connect to MongoDB", "error", err)
	// 	return
	// }
	// mdb := mongoClient.Database(cfg.MongoDB.DatabaseName)

	// Postgres setup
	db, err := sql.Open(constants.Postgres, cfg.Postgres.ConnString)
	if err != nil {
		appLogger.Error("Failed to connect to PostgreSQL", "error", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			appLogger.Error("Failed to close PostgreSQL connection", "error", err)
		}
	}()

	// Firestore setup
	firestoreClient := firestoredb.NewFireStoreClient(cfg.FireStore.ProjectID, appLogger)
	fsClient, err := firestoreClient.Create(ctx)
	if err != nil {
		appLogger.Error("Failed to create Firestore client:", err)
		return
	}
	defer func() {
		if err := fsClient.Close(); err != nil {
			appLogger.Error("Failed to close Firestore client", "error", err)
		}
	}()

	address := cfg.Redis.Host + ":" + cfg.Redis.Port
	//Redis setup
	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
	if redisHost == "" {
		redisHost = constants.RedisHost
	}
	if redisPort == "" {
		redisPort = constants.RedisPort
	}
	
	rdb := redis.NewClient(&redis.Options{
		Addr:     address,
		Addr:     redisHost + redisPort,
		Password: cfg.Redis.Password,
		DB:       0,
	})

	_, err = rdb.Ping(ctx).Result()
	if err != nil {
		appLogger.Error("Could not connect to Redis: %v", err)
	}

	statsCache := cache.NewRedisCache[dto.StatsResponse](rdb, "stats", appLogger)
	defer func() {
		err := statsCache.Close(ctx)
		if err != nil {
			appLogger.Error("Error closing cache: %v", err)
		}
	}()
	statsCacheService := services.NewRedisStatsCacheService(statsCache)

	// Repository layer
	// eventRepo := mongo.NewMongoEventRepository(mdb, appLogger)
	eventRepo := firestore.NewFirestoreEventRepository(fsClient, appLogger)
	// statsRepo := mongo.NewMongoEventStatsRepository(mdb, appLogger)
	statsRepo := firestore.NewFirestoreStatsRepository(fsClient, appLogger)
	projectRepo := postgres.NewPostgresProjectRepository(db, appLogger)

	// Service layer
	eventService := services.NewEventService(eventRepo, projectRepo)
	projectService := services.NewProjectService(projectRepo)
	statsService := services.NewStatsService(statsRepo, statsCacheService, appLogger)

	srv := server.NewServer(appLogger, eventService, projectService, statsService)

	// Замість constants.ServerPort беремо порт із змінної середовища
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port

	appLogger.Info("Server is running on http://localhost" + addr)
	if err := http.ListenAndServe(addr, srv.Handler); err != nil {
		appLogger.Error("Server failed to start", "error", err)
	}

	// if err := mongoClient.Disconnect(ctx); err != nil {
	// 	appLogger.Error("Failed to disconnect Mongo client", "error", err)
	// }
}
