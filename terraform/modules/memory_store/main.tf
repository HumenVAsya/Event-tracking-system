resource "google_project_service" "redis" {
  project = var.project_id
  service = "redis.googleapis.com"
}

resource "google_redis_instance" "cache" {
  name           = "event-tracking-cache"
  region         = "us-west1"
  tier           = "BASIC"
  memory_size_gb = 1
  project        = var.project_id
}
