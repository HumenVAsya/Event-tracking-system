package server

import (
	"net/http"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Server struct {
	http.Handler
}

func NewServer(MDB *mongo.Database) *Server {
	router := NewRouter(MDB)

	return &Server{
		Handler: router,
	}
}