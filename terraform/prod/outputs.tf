output "cloud_run_url" {
  value = module.cloud_run.service_url
}

output "pubsub_topic_id" {
  value = module.pubsub.topic_id
}

output "pubsub_subscription_id" {
  value = module.pubsub.subscription_id
}

output "firestore_database_name" {
  value = module.firestore.database_name
}

output "sql_instance_connection_name" {
  value = module.sql.instance_connection_name
}

output "sql_instance_ip" {
  value = module.sql.instance_ip
}

output "redis_host" {
  value = module.redis.host
}

output "redis_port" {
  value = module.redis.port
}
