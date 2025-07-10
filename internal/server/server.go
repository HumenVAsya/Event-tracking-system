package server

import "net/http"

type Server struct {
	http.Handler
}

func NewServer() *Server {
	router := NewRouter()

	return &Server{
		Handler: router,
	}
}