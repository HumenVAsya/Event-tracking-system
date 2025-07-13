package server

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/events"
)

type Server struct {
	http.Handler
}

func NewServer(eventsRepo events.EventRepository) *Server {
	router := NewRouter(eventsRepo)

	return &Server{
		Handler: router,
	}
}