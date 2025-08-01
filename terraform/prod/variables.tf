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
  description = "Database password"
  type        = string
  sensitive   = true
}

variable "redis_password" {
  description = "Redis password"
  type        = string
  sensitive   = true
} 