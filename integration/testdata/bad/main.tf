terraform {
  required_providers {
    anthropic = {
      source = "example/anthropic"
    }
  }
}

variable "token" {
  type = string
}

provider "anthropic" {
  api_key         = "example-key"
  organization_id = "00000000-0000-0000-0000-000000000000"
}

resource "anthropic_beta_environment" "packages_blocked" {
  name = "packages-blocked"
  config = {
    cloud = {
      networking = {
        limited = { allowed_hosts = ["api.example.com"] }
      }
      packages = { pip = ["pandas"] }
    }
  }
}

resource "anthropic_beta_environment" "unrestricted" {
  name   = "unrestricted"
  config = { cloud = { networking = { unrestricted = {} } } }
}

resource "anthropic_beta_vault_credential" "no_version" {
  vault_id = "vlt_example"
  auth = {
    static_bearer = {
      mcp_server_url = "https://mcp.example.com/sse"
      token_wo       = var.token
    }
  }
}

resource "anthropic_federation_rule" "no_condition" {
  issuer_id    = "fdis_example"
  name         = "no-condition"
  oauth_scope  = "workspace:developer"
  workspace_id = "wrkspc_example"
  target       = { service_account = { service_account_id = "svac_example" } }

  match = {
    audience       = "https://api.example.com"
    subject_prefix = "*"
    claims         = { iss = "https://token.actions.githubusercontent.com" }
    condition      = "true"
  }
}

resource "anthropic_beta_rbac_group" "superseded" {
  name = "superseded"
}
