# Simplified Variables
# Matches cost calculation: $94.79/month

variable "project_id" {
  description = "GCP Project ID"
  type        = string
}

variable "cloudrun_image" {
  description = "Docker image for Cloud Run service"
  type        = string
}

variable "db_password" {
  description = "Database34433f)password"
  type        = string
  sensitive   = true
} 