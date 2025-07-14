package main

import (
	"os"
	"log"
	"net/http"	
	"database/sql"

	_ "github.com/lib/pq"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/postgres"
	"context"

	"github.com/joho/godotenv"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/events"
	appMongo "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/database/mongo"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/server"
)

func main() {
	

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}


	ctx := context.Background()
	client := appMongo.GetClient(ctx)
	mdb := client.Database("event_tracking_system")

	eventsRepo := events.NewEventRepository(mdb)

	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			panic(err)
		}
	}()

	connStr := os.Getenv("PG_CONN_STRING")
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    projectRepo := database.NewPostgresProjectRepository(db)

	server := server.NewServer(eventsRepo, projectRepo)

	log.Println("Server is running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", server))
}
