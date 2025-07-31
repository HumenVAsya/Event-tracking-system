# Enable required APIs first
resource "google_project_service" "vpcaccess" {
  project = var.project_id
  service = "vpcaccess.googleapis.com"
  
  disable_on_destroy = false
}

resource "google_project_service" "run" {
  project = var.project_id
  service = "run.googleapis.com"
}

resource "google_project_service" "sql" {
  project = var.project_id
  service = "sqladmin.googleapis.com"
}

resource "google_project_service" "redis" {
  project = var.project_id
  service = "redis.googleapis.com"
}

resource "google_project_service" "pubsub" {
  project = var.project_id
  service = "pubsub.googleapis.com"
}

resource "google_project_service" "firestore" {
  project = var.project_id
  service = "firestore.googleapis.com"
}

resource "google_project_service" "logging" {
  project = var.project_id
  service = "logging.googleapis.com"
}

resource "google_project_service" "secretmanager" {
  project = var.project_id
  service = "secretmanager.googleapis.com"
}

resource "google_project_service" "compute" {
  project = var.project_id
  service = "compute.googleapis.com"
}

# VPC Access Connector - depends on API being enabled
resource "google_vpc_access_connector" "serverless" {
  depends_on = [google_project_service.vpcaccess]
  
  name           = "serverless-connector"
  region         = "us-west1"
  network        = "default"
  ip_cidr_range  = "10.8.0.0/28"
  min_throughput = 200
  max_throughput = 300
  project        = var.project_id
}

# Service Account
resource "google_service_account" "api" {
  account_id   = "event-tracking-api"
  display_name = "Event Tracking API Service Account"
  project      = var.project_id
}

# IAM Permissions
resource "google_project_iam_member" "api_pubsub" {
  project = var.project_id
  role    = "roles/pubsub.publisher"
  member  = "serviceAccount:${google_service_account.api.email}"
}

resource "google_project_iam_member" "api_firestore" {
  project = var.project_id
  role    = "roles/datastore.user"
  member  = "serviceAccount:${google_service_account.api.email}"
}

resource "google_project_iam_member" "api_sql" {
  project = var.project_id
  role    = "roles/cloudsql.client"
  member  = "serviceAccount:${google_service_account.api.email}"
}

resource "google_project_iam_member" "api_logging" {
  project = var.project_id
  role    = "roles/logging.logWriter"
  member  = "serviceAccount:${google_service_account.api.email}"
}

# PostgreSQL Database
resource "google_sql_database_instance" "db" {
  name             = "event-tracking-db"
  region           = "us-west1"
  database_version = "POSTGRES_14"
  project          = var.project_id

  settings {
    tier      = "db-f1-micro"  # Micro instance
    disk_size = 10              # 10GB storage
  }
}

resource "google_sql_database" "main" {
  name     = "event_tracking"
  instance = google_sql_database_instance.db.name
  project  = var.project_id
}

resource "google_sql_user" "app" {
  name     = "event_tracking_user"
  instance = google_sql_database_instance.db.name
  password = var.db_password
  project  = var.project_id
}

# Redis Cache
resource "google_redis_instance" "cache" {
  name           = "event-tracking-cache"
  region         = "us-west1"
  tier           = "BASIC"
  memory_size_gb = 1  # 1GB memory
  project        = var.project_id
}

# Pub/Sub Topic
resource "google_pubsub_topic" "events" {
  name    = "event-tracking-events"
  project = var.project_id
}

# Pub/Sub Subscriptions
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

# Firestore Database
resource "google_firestore_database" "main" {
  name        = "(default)"
  project     = var.project_id
  location_id = "us-west2"
  type        = "FIRESTORE_NATIVE"
}

# Cloud Run Service
resource "google_cloud_run_service" "api" {
  depends_on = [google_vpc_access_connector.serverless]
  
  name     = "event-tracking-api"
  location = "us-west1"
  project  = var.project_id

  template {
    metadata {
      annotations = {
        "run.googleapis.com/execution-environment" = "gen2"
        "run.googleapis.com/vpc-access-connector"  = google_vpc_access_connector.serverless.id
        "run.googleapis.com/vpc-egress"            = "all-traffic"
        "deploy-timestamp"                         = timestamp()
      }
    }
    
    spec {
      service_account_name = google_service_account.api.email
      containers {
        image = var.cloudrun_image
        
        resources {
          limits = {
            cpu    = "1000m"  # 1 vCPU
            memory = "512Mi"   # 512 MB
          }
        }
        
        env {
          name  = "PG_CONN_STRING"
          value = "host=34.19.93.209 user=event_tracking_user password=notQWERTY dbname=event_tracking sslmode=require"
        }
        env {
          name  = "REDIS_HOST"
          value = google_redis_instance.cache.host
        }
        env {
          name  = "REDIS_PORT"
          value = tostring(google_redis_instance.cache.port)
        }
        env {
          name  = "REDIS_PASSWORD"
          value = var.redis_password
        }
        # Додатково для debugging
        env {
          name  = "REDIS_ADDR"
          value = "${google_redis_instance.cache.host}:${google_redis_instance.cache.port}"
        }
        env {
          name  = "GOOGLE_CLOUD_PROJECT"
          value = var.project_id
        }
        env {
          name  = "PUBSUB_TOPIC"
          value = google_pubsub_topic.events.name
        }
        env {
          name  = "ENV"
          value = "production"
        }
        env {
          name  = "SERVER_ADDRESS"
          value = ":3000"
        }
        env {
          name  = "LOG_LEVEL"
          value = "info"
        }
        env {
          name  = "MONGODB_DATABASE"
          value = "event_tracking_system"
        }
        env {
          name  = "FIRESTORE_PROJECT_ID"
          value = var.project_id
        }
      }
    }
  }
}

# Allow unauthenticated access to Cloud Run service
resource "google_cloud_run_service_iam_member" "public_access" {
  location = google_cloud_run_service.api.location
  project  = var.project_id
  service  = google_cloud_run_service.api.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}