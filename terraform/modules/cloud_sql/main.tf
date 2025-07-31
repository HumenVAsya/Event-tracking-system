resource "google_project_service" "sql" {
  project = var.project_id
  service = "sqladmin.googleapis.com"
}

resource "google_sql_database_instance" "db" {
  name             = "event-tracking-db"
  region           = "us-west1"
  database_version = "POSTGRES_14"
  project          = var.project_id

  deletion_protection = false

  settings {
    tier      = "db-f1-micro"  # Micro instance
    disk_size = 10              # 10GB storage
  }
}

resource "google_sql_database" "main" {
  name     = "event_tracking"
  instance = google_sql_database_instance.db.name
  project  = var.project_id
}

resource "google_sql_user" "app" {
  name     = "event_tracking_user"
  instance = google_sql_database_instance.db.name
  password = var.db_password
  project  = var.project_id
}
