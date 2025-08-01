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

	postgreLogger := appLogger.WithGroup("PostgreSQL")
	fsLogger := appLogger.WithGroup("Firestore")
	redisLogger := appLogger.WithGroup("Redis")
	serverLogger := appLogger.WithGroup("Server")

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
		postgreLogger.Error(
			ctx,
			"Failed to connect to PostgreSQL",
			"error", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			postgreLogger.Error(ctx, "Failed to close PostgreSQL connection", "error", err)
		}
	}()

	postgreLogger.Info(ctx, "Connected to PostgreSQL")

	// Firestore setup
	firestoreClient := firestoredb.NewFireStoreClient(cfg.FireStore.ProjectID, appLogger)
	fsClient, err := firestoreClient.Create(ctx)
	if err != nil {
		fsLogger.Error(ctx, "Failed to create Firestore client:", err)
		return
	}
	defer func() {
		if err := fsClient.Close(); err != nil {
			fsLogger.Error(ctx, "Failed to close Firestore client", "error", err)
		}
	}()
	
	fsLogger.Info(ctx, "Connected to Firestore")

	//Redis setup
	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
	
	// Debug logging
	appLogger.Info(ctx,"Redis environment variables", "REDIS_HOST", redisHost, "REDIS_PORT", redisPort)
	
	if redisHost == "" {
		redisHost = constants.RedisHost
		appLogger.Warn(ctx, "Using default REDIS_HOST from constants", "host", redisHost)
	}
	if redisPort == "" {
		redisPort = constants.RedisPort
		appLogger.Warn(ctx, "Using default REDIS_PORT from constants", "port", redisPort)
	}
	
	address := redisHost + ":" + redisPort
	appLogger.Info(ctx, "Attempting to connect to Redis", "address", address)
	
	rdb := redis.NewClient(&redis.Options{
		Addr:     address,
		Password: cfg.Redis.Password,
		DB:       0,
	})

	_, err = rdb.Ping(ctx).Result()
	if err != nil {
		redisLogger.Error(ctx, "Could not connect to Redis: %v", err)
	}

	redisLogger.Info(ctx, "Connected to Redis")

	statsCache := cache.NewRedisCache[dto.StatsResponse](rdb, "stats", appLogger)
	defer func() {
		err := statsCache.Close(ctx)
		if err != nil {
			redisLogger.Error(ctx, "Error closing cache: %v", err)
		}
	}()
	
	statsCacheService := services.NewRedisStatsCacheService(statsCache, redisLogger)

	// Repository layer
	// eventRepo := mongo.NewMongoEventRepository(mdb, appLogger)
	eventRepo := firestore.NewFirestoreEventRepository(fsClient, appLogger)
	// statsRepo := mongo.NewMongoEventStatsRepository(mdb, appLogger)
	statsRepo := firestore.NewFirestoreStatsRepository(fsClient, appLogger)
	projectRepo := postgres.NewPostgresProjectRepository(db, appLogger)

	// Service layer
	eventService := services.NewEventService(eventRepo, projectRepo, serverLogger)
	projectService := services.NewProjectService(projectRepo, serverLogger)
	statsService := services.NewStatsService(statsRepo, statsCacheService, appLogger)

	srv := server.NewServer(appLogger, eventService, projectService, statsService)


	serverLogger.Info(ctx, "Server is running on http://localhost:3000")
	if err := http.ListenAndServe(constants.ServerPort, srv.Handler); err != nil {
		serverLogger.Error(ctx, "Server failed to start", "error", err)
	}

	// if err := mongoClient.Disconnect(ctx); err != nil {
	// 	appLogger.Error("Failed to disconnect Mongo client", "error", err)
	// }
}