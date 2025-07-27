module "iam" {
  source      = "../modules/iam"
  project_id  = var.project_id
}

module "cloud_run" {
  source                 = "../modules/cloud_run"
  name                   = var.cloudrun_name
  region                 = var.region
  cpu                    = var.cloudrun_cpu
  memory                 = var.cloudrun_memory
  project_id             = var.project_id
  target_service_account = module.iam.service_account_email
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
  source            = "../modules/sql"
  instance_name     = var.sql_instance_name
  region            = var.region
  tier              = var.sql_tier
  storage_gb        = var.sql_storage_gb
  project_id        = var.project_id
  database_name     = var.sql_database_name
  database_user     = var.sql_database_user
  database_password = var.sql_database_password
}

module "redis" {
  source         = "../modules/redis"
  name           = var.redis_name
  region         = var.region
  memory_size_gb = var.redis_memory_size_gb
  project_id     = var.project_id
}