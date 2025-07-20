package server

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/middleware"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/services"
)

type Server struct {
	logger  logger.Interface
	Handler http.Handler
}

func NewServer(log logger.Interface, eventsService services.EventService, projectService services.ProjectService, statsService services.StatsService) *Server {
	router := NewRouter(eventsService, projectService, statsService)

	loggingHandler := middleware.LoggingMiddleware(log)(router)

	return &Server{
		logger:  log,
		Handler: loggingHandler,
	}
}
