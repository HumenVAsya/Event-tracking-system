package server

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/handlers"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
)

func NewRouter(eventsService services.EventService, projectService services.ProjectService, statsService services.StatsService) http.Handler {
	mux := http.NewServeMux()

	// Handlers layer
	eventHandler := handlers.NewEventHandler(eventsService)
	projectHandler := handlers.NewProjectHandler(projectService)
	statsHandler := handlers.NewStatsHandler(statsService)

	// Routes
	// Projects routes
	mux.Handle("/projects", http.HandlerFunc(projectHandler.Handle))
	mux.Handle("/projects/", http.HandlerFunc(projectHandler.Handle))

	// Events routes
	mux.HandleFunc("POST /events", eventHandler.CreateEvent)
	mux.HandleFunc("GET /events", eventHandler.GetAllEvents)
	mux.HandleFunc("DELETE /events/{id}", eventHandler.DeleteEvent)

	// TODO: Commented due lint error, need to implement actual handlers
	mux.Handle("/stats", http.HandlerFunc(statsHandler.Handle))

	// mux.Handle("/users", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 	w.Write([]byte("Users handler"))
	// }))

	return mux
}
