package server

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/events"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/projects"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/middleware"
)

type Server struct {
	logger  logger.Interface
	Handler http.Handler
}

func NewServer(log logger.Interface, eventsRepo events.EventRepository, projectRepo projects.ProjectRepository) *Server {
	router := NewRouter(eventsRepo, projectRepo)

	loggingHandler := middleware.LoggingMiddleware(log)(router)

	return &Server{
		logger:  log,
		Handler: loggingHandler,
	}
}
