package server

import (
	"net/http"
	
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/projects"
)
type Server struct {
	http.Handler
}

func NewServer(projectRepo projects.ProjectRepository) *Server {
	router := NewRouter(projectRepo)

	return &Server{
		Handler: router,
	}
}