terraform {
  required_version = ">= 1.0"
  
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
  }
  
  provider "google" {
    project = var.project_id
    region  = var.region
  }
}

variable "project_id" {
  description = "GCP project ID"
  type        = string
}

variable "region" {
  description = "GCP region"
  type        = string
  default     = "europe-west6"
}

variable "gemini_api_key" {
  description = "Gemini API key (should be stored in Secret Manager)"
  type        = string
  sensitive  = true
}

# Cloud Run service
resource "google_cloud_run_service" "togaf_service" {
  name     = "togaf-gemini-service"
  location = var.region
  
  template {
    spec {
      containers {
        image = "gcr.io/${var.project_id}/togaf-gemini-service:latest"
        env {
          name  = "GEMINI_API_KEY"
          value = var.gemini_api_key
        }
        resources {
          limits = {
            cpu    = "1000m"
            memory = "512Mi"
          }
        }
      }
    }
  }
  
  traffic {
    percent         = 100
    latest_revision = true
  }
}

# Make service publicly accessible
data "google_iam_policy" "noauth" {
  location    = google_cloud_run_service.togaf_service.location
  namespace   = google_cloud_run_service.togaf_service.namespace
  project     = google_cloud_run_service.togaf_service.project
  
  binding {
    role = "roles/run.invoker"
    members = ["allUsers"]
  }
}

output "service_url" {
  value = google_cloud_run_service.togaf_service.status[0].url
}
