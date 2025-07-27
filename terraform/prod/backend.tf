terraform {
  backend "gcs" {
    bucket = "sandbox-gopher-terraform-state"
    prefix = "state"
  }
}