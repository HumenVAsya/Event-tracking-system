resource "google_project_service" "logging" {
  project = var.project_id
  service = "logging.googleapis.com"
   disable_dependent_services = true
}
