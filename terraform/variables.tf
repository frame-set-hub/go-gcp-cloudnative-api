variable "project_id" {
  description = "GCP project id"
  type        = string
}

variable "region" {
  type    = string
  default = "asia-southeast1"
}

variable "environment" {
  type    = string
  default = "dev"
}

variable "db_password" {
  description = "Cloud SQL postgres password (store in TF_VAR or secrets)"
  type        = string
  sensitive   = true
}

variable "jwt_secret" {
  description = "HS256 secret for JWT"
  type        = string
  sensitive   = true
}

variable "artifact_registry_repo" {
  type    = string
  default = "task-api"
}

variable "api_image" {
  description = "Full image URI for Cloud Run (Artifact Registry)"
  type        = string
  default     = ""
}
