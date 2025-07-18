package server

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/handlers"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
)

func NewRouter(eventsService services.EventService, projectService services.ProjectService) http.Handler {
	mux := http.NewServeMux()

	// Handlers layer
	eventHandler := handlers.NewEventHandler(eventsService)
	projectHandler := handlers.NewProjectHandler(projectService)

	// Routes
	// Projects routes
	mux.Handle("/projects", http.HandlerFunc(projectHandler.Handle))
	mux.Handle("/projects/", http.HandlerFunc(projectHandler.Handle))

	// Events routes
	mux.Handle("/events", http.HandlerFunc(eventHandler.Handle))
	mux.Handle("/events/", http.HandlerFunc(eventHandler.Handle))

	// TODO: Replace with stats package handler
	mux.Handle("/stats", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Stats handler"))
	}))

	// TODO: Replace with users package handler
	mux.Handle("/users", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Users handler"))
	}))

	return mux
}
