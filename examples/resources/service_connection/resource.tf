terraform {
  required_version = ">=1.14.3"

  required_providers {
    azuredevops = {
      source  = "microsoft/azuredevops"
      version = ">=1.13.0"
    }
    azdopowerplatform = {
      source  = "remyloy/azdopowerplatform"
      version = "0.1.0"
    }
  }
}

variable "organization_url" {
  type = string
}

variable "access_token" {
  type      = string
  sensitive = true
}

variable "environment_url" {
  type = string
}

variable "tenant_id" {
  type = string
}

variable "client_id" {
  type = string
}

variable "client_secret" {
  type      = string
  sensitive = true
}

provider "azuredevops" {
  org_service_url       = var.organization_url
  personal_access_token = var.access_token
}

provider "azdopowerplatform" {
  org_service_url       = var.organization_url
  personal_access_token = var.access_token
}

resource "azuredevops_project" "proj" {
  name               = "azdopowerplatform Project"
  visibility         = "private"
  version_control    = "Git"
  work_item_template = "Scrum"
}

resource "azdopowerplatform_powerplatform_service_connection" "dev" {
  project_id      = azuredevops_project.proj.id
  name            = "Power Platform Service Connection"
  environment_url = var.environment_url
  tenant_id       = var.tenant_id
  client_id       = var.client_id
  client_secret   = var.client_secret
}
