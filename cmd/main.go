package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/config"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/mongodb"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/server"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/mongo"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/repositories/postgres"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := config.MustLoad()
	appLogger := logger.NewLogger(cfg.Env)

	//  MongoDB setup
	ctx := context.Background()
	mongoClient := mongodb.GetClient(ctx)
	mdb := mongoClient.Database("event_tracking_system")

	// Postgres setup
	connStr := os.Getenv("PG_CONN_STRING")
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		appLogger.Error("Failed to connect to PostgreSQL", "error", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			appLogger.Error("Failed to close PostgreSQL connection", "error", err)
		}
	}()

	// Repository layer
	eventRepo := mongo.NewMongoEventRepository(mdb, appLogger)
	statsRepo := mongo.NewMongoEventStatsRepository(mdb, appLogger)
	projectRepo := postgres.NewPostgresProjectRepository(db, appLogger)

	// Service layer
	eventService := services.NewEventService(eventRepo)
	projectService := services.NewProjectService(projectRepo)
	statsService := services.NewStatsService(statsRepo)

	srv := server.NewServer(appLogger, eventService, projectService, statsService)

	appLogger.Info("Server is running on http://localhost:3000")
	if err := http.ListenAndServe(":3000", srv.Handler); err != nil {
		appLogger.Error("Server failed to start", "error", err)
	}

	if err := mongoClient.Disconnect(ctx); err != nil {
		appLogger.Error("Failed to disconnect Mongo client", "error", err)
	}
}
