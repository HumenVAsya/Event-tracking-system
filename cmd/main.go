package main

import (
	"os"
	"log"
	"net/http"	
	"database/sql"
	
	_ "github.com/lib/pq"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/database"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/server"
)


func main() {
	connStr := os.Getenv("PG_CONN_STRING")
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    projectRepo := database.NewPostgresProjectRepository(db)

	server := server.NewServer(projectRepo)

	log.Println("Server is running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", server))
}