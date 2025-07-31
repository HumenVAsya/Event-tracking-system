resource "google_project_service" "vpcaccess" {
  project = var.project_id
  service = "vpcaccess.googleapis.com"
  disable_on_destroy = false
}

resource "google_project_service" "compute" {
  project = var.project_id
  service = "compute.googleapis.com"
  disable_dependent_services = true
}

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