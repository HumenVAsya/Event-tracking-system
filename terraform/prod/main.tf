module "cloud_run" {
  source                 = "../modules/cloud_run"
  name                   = var.cloudrun_name
  region                 = var.region
  cpu                    = var.cloudrun_cpu
  memory                 = var.cloudrun_memory
  project_id             = var.project_id
  target_service_account = var.cloudrun_service_account
  image                  = var.cloudrun_image
  db_host                = module.sql.instance_ip
  db_port                = "5432"
  redis_host             = module.redis.host
  redis_port             = module.redis.port
  pubsub_topic           = module.pubsub.topic_name
}

module "pubsub" {
  source              = "../modules/pubsub"
  topic_name          = var.pubsub_topic_name
  subscription_name   = var.pubsub_subscription_name
  subscription_name_2 = var.pubsub_subscription_name_2
  project_id          = var.project_id
}

module "firestore" {
  source      = "../modules/firestore"
  project_id  = var.project_id
  location_id = var.firestore_location_id
}

module "sql" {
  source        = "../modules/sql"
  instance_name = var.sql_instance_name
  region        = var.region
  tier          = var.sql_tier
  storage_gb    = var.sql_storage_gb
  project_id    = var.project_id
}

module "redis" {
  source         = "../modules/redis"
  name           = var.redis_name
  region         = var.region
  memory_size_gb = var.redis_memory_size_gb
  project_id     = var.project_id
}

module "iam" {
  source                          = "../modules/iam"
  project_id                      = var.project_id
  cloud_run_service_account_email = module.cloud_run.service_account_email
  pubsub_topic_id                 = module.pubsub.topic_id
  firestore_database_id           = module.firestore.database_name
  redis_instance_id               = module.redis.host
  sql_instance_id                 = module.sql.instance_connection_name
}