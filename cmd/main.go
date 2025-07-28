package main

import (
	"context"
	"database/sql"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/constants"
	"net/http"

	"github.com/go-redis/redis/v8"
	_ "github.com/lib/pq"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/config"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/cache/redis"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/mongodb"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/server"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/mongo"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/postgres"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
)

func main() {
	cfg := config.MustLoad()
	appLogger := logger.NewLogger(cfg.Env)

	//  MongoDB setup
	ctx := context.Background()
	mongoClient, err := mongodb.NewMongoStorage(cfg.MongoDB.URI, appLogger).Client(ctx)
	if err != nil {
		appLogger.Error("Failed to connect to MongoDB", "error", err)
		return
	}
	mdb := mongoClient.Database(cfg.MongoDB.DatabaseName)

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

	//Redis setup
	rdb := redis.NewClient(&redis.Options{
		Addr:     constants.RedisHost + constants.RedisPort,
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
	eventRepo := mongo.NewMongoEventRepository(mdb, appLogger)
	statsRepo := mongo.NewMongoEventStatsRepository(mdb, appLogger)
	projectRepo := postgres.NewPostgresProjectRepository(db, appLogger)

	// Service layer
	eventService := services.NewEventService(eventRepo, projectRepo)
	projectService := services.NewProjectService(projectRepo)
	statsService := services.NewStatsService(statsRepo, statsCacheService, appLogger)

	srv := server.NewServer(appLogger, eventService, projectService, statsService)

	appLogger.Info("Server is running on http://localhost:3000")
	if err := http.ListenAndServe(constants.ServerPort, srv.Handler); err != nil {
		appLogger.Error("Server failed to start", "error", err)
	}

	if err := mongoClient.Disconnect(ctx); err != nil {
		appLogger.Error("Failed to disconnect Mongo client", "error", err)
	}
}
