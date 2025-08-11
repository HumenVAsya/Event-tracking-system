// Outputs for IAM module

output "api_service_account_email" {
  description = "Service account email for Cloud Run."
  value       = google_service_account.api.email
}
