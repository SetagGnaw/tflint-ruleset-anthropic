package rules

import "testing"

func TestAnthropicHardcodedSecret(t *testing.T) {
	runCases(t, NewAnthropicHardcodedSecretRule(), []ruleCase{
		{
			name: "provider",
			content: `
provider "anthropic" {
  api_key = "example-key"
}

provider "anthropic" {
  alias      = "token"
  auth_token = "example-token"
}`,
			want: []string{"2: `api_key` is hardcoded.", "7: `auth_token` is hardcoded."},
		},
		{
			name: "write-only arguments",
			content: `
resource "anthropic_beta_vault_credential" "oauth" {
  auth = {
    mcp_oauth = {
      access_token_wo = "example-access"
      refresh = {
        refresh_token_wo = "example-refresh"
        token_endpoint_auth = {
          client_secret_post = { client_secret_wo = "example-secret" }
        }
      }
    }
  }
}

resource "anthropic_beta_deployment" "example" {
  resources = [
    { file = { file_id = "file_example" } },
    { github_repository = { authorization_token_wo = "example-token" } },
  ]
}

resource "anthropic_telemetry_destination" "example" {
  headers_wo = {
    authorization = "Bearer example"
    x-tenant      = "research"
  }
}`,
			want: []string{
				"4: `access_token_wo` is hardcoded.",
				"6: `refresh_token_wo` is hardcoded.",
				"8: `client_secret_wo` is hardcoded.",
				"18: `authorization_token_wo` is hardcoded.",
				"24: `headers_wo.authorization` is hardcoded.",
			},
		},
		{
			name:     "JSON syntax",
			filename: "main.tf.json",
			content: `
{
  "provider": {"anthropic": {"api_key": "example-key"}},
  "resource": {
    "anthropic_beta_vault_credential": {
      "literal": {"auth": {"static_bearer": {"token_wo": "example-token"}}},
      "variable": {"auth": {"static_bearer": {"token_wo": "${var.token}"}}},
      "function": {"auth": {"static_bearer": {"token_wo": "${file(\"token\")}"}}}
    }
  }
}`,
			want: []string{"2: `api_key` is hardcoded.", "5: `token_wo` is hardcoded."},
		},
		{
			name: "references, functions, and unset values",
			content: `
variable "token" {
  default = "example-token"
}

provider "anthropic" {
  api_key    = var.token
  auth_token = null
}

resource "anthropic_beta_vault_credential" "example" {
  auth = {
    static_bearer        = { token_wo = file("token") }
    environment_variable = { secret_value_wo = "${var.token}-suffix" }
    mcp_oauth            = { access_token_wo = "" }
  }
}

provider "other" {
  api_key = "example-key"
}`,
		},
	})
}
