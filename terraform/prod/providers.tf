terraform {
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "6.27.0"
    }
  }
}

# Temporarily commented out impersonation to avoid circular dependency
# provider "google" {
#   alias = "impersonation"
#   scopes = [
#     "https://www.googleapis.com/auth/cloud-platform"
#   ]
# }

# data "google_service_account_access_token" "default" {
#   provider = google.impersonation
#   target_service_account = var.cloudrun_service_account
#   scopes = ["cloud-platform"]
#   lifetime = "900s"
# }

provider "google" {
  project = var.project_id
  region  = var.region
}