package server

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/events"
)

func NewRouter(eventsRepo events.EventRepository) http.Handler {
	mux := http.NewServeMux()

	eventHandler := events.NewEventHandler(eventsRepo)

	mux.Handle("/events", http.HandlerFunc(eventHandler.Handle))
	mux.Handle("/events/", http.HandlerFunc(eventHandler.Handle))
	// TODO: Replace with projects package handler
	mux.Handle("/projects", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Projects handler"))
	}))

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
