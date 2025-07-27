terraform {
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "6.27.0"
    }
  }
  
  backend "gcs" {
    bucket = "sandbox-gopher-terraform-state"
    prefix = "state"
  }
}

provider "google" {
  project = var.project_id
  region  = "us-west1"
} 