output "vpc_connector_id" {
  description = "ID of the VPC Access Connector for Cloud Run."
  value       = google_vpc_access_connector.serverless.id
}
