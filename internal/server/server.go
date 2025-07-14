package server

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/events"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/projects"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
)

type Server struct {
	logger  logger.Interface
	Handler http.Handler
}

func NewServer(log logger.Interface, eventsRepo events.EventRepository, projectRepo projects.ProjectRepository) *Server {
	router := NewRouter(eventsRepo, projectRepo)

	return &Server{
		logger:  log,
		Handler: router,
	}
}
