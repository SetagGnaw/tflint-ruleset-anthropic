terraform {
  required_providers {
    anthropic = {
      source  = "anthropics/anthropic"
      version = "~> 0.5.1"
    }
  }
}

variable "token" {
  type      = string
  sensitive = true
}

variable "subject" {
  type = string
}

variable "allow_package_managers" {
  type      = bool
  default   = true
  sensitive = true
}

provider "anthropic" {
  organization_id = "00000000-0000-0000-0000-000000000000"
}

resource "anthropic_beta_environment" "python" {
  name = "python"
  config = {
    cloud = {
      networking = {
        limited = { allow_package_managers = var.allow_package_managers }
      }
      packages = { pip = ["pandas"] }
    }
  }
}

resource "anthropic_beta_vault" "example" {
  display_name = "example"
}

resource "anthropic_beta_vault_credential" "example" {
  vault_id = anthropic_beta_vault.example.id
  auth = {
    static_bearer = {
      mcp_server_url   = "https://mcp.example.com/sse"
      token_wo         = var.token
      token_wo_version = 1
    }
  }
}

resource "anthropic_federation_rule" "example" {
  issuer_id    = "fdis_example"
  name         = "example"
  oauth_scope  = "workspace:developer"
  workspace_id = "wrkspc_example"
  match        = { subject_prefix = var.subject }
  target       = { service_account = { service_account_id = "svac_example" } }
}

resource "anthropic_rbac_group" "example" {
  name = "example"
}
