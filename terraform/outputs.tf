output "cloud_run_url" {
  value       = try(google_cloud_run_v2_service.api[0].uri, null)
  description = "HTTPS URL of the API service (null until api_image is set)"
}

output "cloud_sql_connection_name" {
  value       = google_sql_database_instance.main.connection_name
  description = "Instance connection name for Cloud SQL Auth Proxy / Cloud Run"
}

output "pubsub_topic" {
  value = google_pubsub_topic.task_events.name
}

output "pubsub_subscription" {
  value = google_pubsub_subscription.task_events_sub.name
}
