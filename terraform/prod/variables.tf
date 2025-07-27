variable "project_id" {
  description = "The ID of the GCP project"
  type        = string
}

variable "region" {
  description = "The region for the GCP resources"
  type        = string
  default     = "us-west1"
}

# Cloud Run
variable "cloudrun_name" {
  description = "Cloud Run service name"
  type        = string
  default     = "prod-cloudrun-api"
}
variable "cloudrun_cpu" {
  description = "Cloud Run CPU (vCPU-seconds)"
  type        = number
  default     = 1000
}
variable "cloudrun_memory" {
  description = "Cloud Run Memory (MB-seconds)"
  type        = number
  default     = 512
}

# Pub/Sub
variable "pubsub_topic_name" {
  description = "Pub/Sub topic name"
  type        = string
  default     = "prod-pubsub-events-topic"
}
variable "pubsub_subscription_name" {
  description = "Pub/Sub subscription name"
  type        = string
  default     = "prod-pubsub-events-sub"
}
variable "pubsub_subscription_name_2" {
  description = "Second Pub/Sub subscription name"
  type        = string
  default     = "prod-pubsub-events-sub-backlog"
}

# Firestore
variable "firestore_location_id" {
  description = "Firestore location"
  type        = string
  default     = "us-west2"
}

# SQL
variable "sql_instance_name" {
  description = "Cloud SQL instance name"
  type        = string
  default     = "prod-sql-postgres-primary"
}
variable "sql_tier" {
  description = "Cloud SQL machine type tier"
  type        = string
  default     = "db-f1-micro"
}
variable "sql_storage_gb" {
  description = "Cloud SQL storage in GB"
  type        = number
  default     = 10
}
variable "sql_database_name" {
  description = "Cloud SQL database name"
  type        = string
  default     = "event_tracking"
}
variable "sql_database_user" {
  description = "Cloud SQL database user"
  type        = string
  default     = "event_tracking_user"
}
variable "sql_database_password" {
  description = "Cloud SQL database password"
  type        = string
  sensitive   = true
}

# Redis
variable "redis_name" {
  description = "Redis instance name"
  type        = string
  default     = "prod-redis"
}
variable "redis_memory_size_gb" {
  description = "Redis memory size in GB"
  type        = number
  default     = 1
}

variable "cloudrun_service_account" {
  description = "Service account email for Cloud Run"
  type        = string
}

variable "cloudrun_image" {
  description = "Docker image for Cloud Run service"
  type        = string
}