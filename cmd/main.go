package main

import (
	"log"
	"net/http"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/server"
)


func main() {
	server := server.NewServer()
	log.Println("Server is running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", server))
}