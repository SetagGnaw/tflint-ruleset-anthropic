package rules

import "testing"

func TestAnthropicWriteOnlyVersionMissing(t *testing.T) {
	runCases(t, NewAnthropicWriteOnlyVersionMissingRule(), []ruleCase{
		{
			name: "no version",
			content: `
variable "token" {}

resource "anthropic_beta_vault_credential" "example" {
  auth = {
    static_bearer = {
      token_wo = var.token
    }
  }
}

resource "anthropic_telemetry_destination" "example" {
  headers_wo = var.token
}

resource "anthropic_beta_deployment" "example" {
  resources = [
    { github_repository = { authorization_token_wo = var.token } },
    { github_repository = { authorization_token_wo = var.token, authorization_token_wo_version = 1 } },
  ]
}`,
			want: []string{
				"6: `token_wo` is set without `token_wo_version`.",
				"12: `headers_wo` is set without `headers_wo_version`.",
				"17: `authorization_token_wo` is set without `authorization_token_wo_version`.",
			},
		},
		{
			name: "null version",
			content: `
variable "token" {}

resource "anthropic_telemetry_destination" "example" {
  headers_wo         = var.token
  headers_wo_version = null
}`,
			want: []string{"4: `headers_wo` is set without `headers_wo_version`."},
		},
		{
			name: "version set, or argument not set",
			content: `
variable "token" {}

resource "anthropic_beta_vault_credential" "example" {
  auth = {
    static_bearer = {
      token_wo         = var.token
      token_wo_version = 1
    }
    mcp_oauth = { access_token_wo = null }
  }
}

resource "anthropic_telemetry_destination" "example" {
  headers_wo         = var.token
  headers_wo_version = 1
}

resource "anthropic_telemetry_destination" "none" {
  headers_wo = null
}`,
		},
	})
}
