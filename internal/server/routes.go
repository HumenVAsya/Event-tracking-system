package server

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/api/projects"
)

func NewRouter(projectRepo projects.ProjectRepository) http.Handler {
	mux := http.NewServeMux()

	// TODO: Replace with events package handler
	mux.Handle("/events", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Events handler"))
	}))

	mux.Handle("/projects", projects.NewProjectHandler(projectRepo))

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
