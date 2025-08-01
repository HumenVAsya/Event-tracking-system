resource "google_project_service" "run" {
  project = var.project_id
  service = "run.googleapis.com"
}

resource "google_cloud_run_service" "api" {
  depends_on = [var.vpc_connector_id]

  name     = "event-tracking-api"
  location = "us-west1"
  project  = var.project_id

  template {
    metadata {
      annotations = {
        "run.googleapis.com/execution-environment" = "gen2"
        "run.googleapis.com/vpc-access-connector"  = var.vpc_connector_id
        "run.googleapis.com/vpc-egress"            = "all-traffic"
        "deploy-timestamp"                         = timestamp()
      }
    }
    spec {
      service_account_name = var.service_account_email
      containers {
        image = var.cloudrun_image
        resources {
          limits = {
            cpu    = "1000m"
            memory = "512Mi"
          }
        }
      }
    }
  }
}

resource "google_cloud_run_service_iam_member" "public_access" {
  location = google_cloud_run_service.api.location
  project  = var.project_id
  service  = google_cloud_run_service.api.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}
