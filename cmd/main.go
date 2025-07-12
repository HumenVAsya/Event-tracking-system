package main

import (
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/config"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/server"
)


func main() {
	cfg := config.MustLoad()
	
	log := logger.NewLogger(cfg.Env)

	server := server.NewServer(log)
	log.Info("Server is running on http://localhost:3000")
	if err := http.ListenAndServe(":3000", server.Handler); err != nil {
		log.Error("Server failed to start", "error", err)
	}
}