package main

import (
	"context"
	"log"
	"net/http"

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

	server := server.NewServer(eventsRepo)

	log.Println("Server is running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", server))
}
