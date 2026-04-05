resource "google_artifact_registry_repository" "api" {
  location      = var.region
  repository_id = var.artifact_registry_repo
  format        = "DOCKER"
}

resource "google_cloud_run_v2_service" "api" {
  count = var.api_image != "" ? 1 : 0

  name     = "${var.environment}-task-api"
  location = var.region

  template {
    service_account = google_service_account.api.email

    volumes {
      name = "cloudsql"
      cloud_sql_instance {
        instances = [google_sql_database_instance.main.connection_name]
      }
    }

    containers {
      image = var.api_image

      volume_mounts {
        name       = "cloudsql"
        mount_path = "/cloudsql"
      }

      env {
        name  = "PORT"
        value = "8080"
      }
      env {
        name  = "GCP_PROJECT_ID"
        value = var.project_id
      }
      env {
        name  = "PUBSUB_TOPIC_ID"
        value = google_pubsub_topic.task_events.name
      }
      env {
        name  = "PUBSUB_SUBSCRIPTION_ID"
        value = google_pubsub_subscription.task_events_sub.name
      }
      env {
        name = "DATABASE_URL"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.database_url.name
            version = google_secret_manager_secret_version.database_url.version
          }
        }
      }
      env {
        name = "JWT_SECRET"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.jwt_secret.name
            version = google_secret_manager_secret_version.jwt_secret.version
          }
        }
      }
    }
  }

  ingress = "INGRESS_TRAFFIC_ALL"
}

resource "google_cloud_run_v2_service_iam_member" "api_public" {
  count = var.api_image != "" ? 1 : 0

  location = google_cloud_run_v2_service.api[0].location
  name     = google_cloud_run_v2_service.api[0].name
  role     = "roles/run.invoker"
  member   = "allUsers"
}
