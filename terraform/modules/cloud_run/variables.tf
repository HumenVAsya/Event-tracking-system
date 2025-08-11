variable "project_id" {
  description = "GCP project ID"
  type        = string
}

variable "vpc_connector_id" {
  description = "VPC Access Connector ID for Cloud Run"
  type        = string
}

variable "service_account_email" {
  description = "Service account email for Cloud Run"
  type        = string
}

variable "cloudrun_image" {
  description = "Docker image for Cloud Run deployment"
  type        = string
}

variable "env_vars" {
  description = "Environment variables for Cloud Run container"
  type        = list(object({
    name  = string
    value = string
  }))
}
