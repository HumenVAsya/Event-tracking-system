package server

import (
	"net/http"
	
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/projects"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/events"
)

type Server struct {
	http.Handler
}

func NewServer(eventsRepo events.EventRepository, projectRepo projects.ProjectRepository) *Server {
	router := NewRouter(eventsRepo, projectRepo)

	return &Server{
		Handler: router,
	}
}