package server

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
)

type Server struct {
	logger logger.Interface
	Handler http.Handler
}

func NewServer(log logger.Interface) *Server {
	router := NewRouter()
	return &Server{
			logger:  log, 
			Handler: router,
	}
}

// func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
// 	s.logger.Info("Events endpoint accessed", 
// 		"method", r.Method,
// 		"path", r.URL.Path,
// 	)
// 	w.Write([]byte("Events handler"))
// }