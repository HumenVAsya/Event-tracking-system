# Simplified Outputs

output "cloud_run_url" {
  description = "Cloud Run service URL"
  value       = google_cloud_run_service.api.status[0].url
}

output "database_ip" {
  description = "Database IP address"
  value       = google_sql_database_instance.db.public_ip_address
}

output "redis_host" {
  description = "Redis host"
  value       = google_redis_instance.cache.host
}

output "pubsub_topic" {
  description = "Pub/Sub topic name"
  value       = google_pubsub_topic.events.name
}

output "service_account_email" {
  description = "Service account email"
  value       = google_service_account.api.email
}

output "logging_info" {
  description = "Information about logging setup"
  value = {
    project_id = var.project_id
    service_name = google_cloud_run_service.api.name
    log_filter = "resource.type=\"cloud_run_revision\" AND resource.labels.service_name=\"${google_cloud_run_service.api.name}\""
  }
} 