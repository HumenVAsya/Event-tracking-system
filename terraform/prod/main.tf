module "vpc" {
  source     = "../modules/vpc"
  project_id = var.project_id
}

module "cloud_sql" {
  source      = "../modules/cloud_sql"
  project_id  = var.project_id
  db_password = var.db_password
}

module "memory_store" {
  source     = "../modules/memory_store"
  project_id = var.project_id
}

module "firestore" {
  source     = "../modules/firestore"
  project_id = var.project_id
}

module "iam" {
  source     = "../modules/iam"
  project_id = var.project_id
}


module "pubsub" {
  source     = "../modules/pubsub"
  project_id = var.project_id
}

module "logging" {
  source     = "../modules/logging"
  project_id = var.project_id
}

module "cloud_run" {
  source                = "../modules/cloud_run"
  project_id            = var.project_id
  vpc_connector_id      = module.vpc.vpc_connector_id
  service_account_email = module.iam.api_service_account_email # потрібно додати output у iam
  cloudrun_image        = var.cloudrun_image
  env_vars = [
    // Тут потрібно зібрати всі env з оригінального ресурсу
  ]
}
