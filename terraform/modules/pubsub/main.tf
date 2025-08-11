resource "google_project_service" "pubsub" {
  project = var.project_id
  service = "pubsub.googleapis.com"
   disable_dependent_services = true
}

resource "google_pubsub_topic" "events" {
  name    = "event-tracking-events"
  project = var.project_id
}

resource "google_pubsub_subscription" "main" {
  name    = "event-tracking-events-sub"
  topic   = google_pubsub_topic.events.id
  project = var.project_id
}

resource "google_pubsub_subscription" "backlog" {
  name    = "event-tracking-events-backlog"
  topic   = google_pubsub_topic.events.id
  project = var.project_id
}
