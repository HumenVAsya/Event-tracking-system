package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
	"github.com/joho/godotenv"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/events"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/config"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/mongo"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/postgres"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := config.MustLoad()

	appLogger := logger.NewLogger(cfg.Env)

	ctx := context.Background()
	mongoClient := mongo.GetClient(ctx)
	mdb := mongoClient.Database("event_tracking_system")
	eventsRepo := events.NewEventRepository(mdb)

	connStr := os.Getenv("PG_CONN_STRING")
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		appLogger.Error("Failed to connect to PostgreSQL", "error", err)
	}
	defer db.Close()

	projectRepo := database.NewPostgresProjectRepository(db)

	srv := server.NewServer(appLogger, eventsRepo, projectRepo)

	appLogger.Info("Server is running on http://localhost:3000")
	if err := http.ListenAndServe(":3000", srv.Handler); err != nil {
		appLogger.Error("Server failed to start", "error", err)
	}

	if err := mongoClient.Disconnect(ctx); err != nil {
		appLogger.Error("Failed to disconnect Mongo client", "error", err)
	}
}
