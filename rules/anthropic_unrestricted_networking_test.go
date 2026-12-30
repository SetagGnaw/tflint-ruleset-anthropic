package rules

import "testing"

func TestAnthropicUnrestrictedNetworking(t *testing.T) {
	runCases(t, NewAnthropicUnrestrictedNetworkingRule(), []ruleCase{
		{
			name: "unrestricted",
			content: `
resource "anthropic_beta_environment" "example" {
  config = { cloud = { networking = { unrestricted = {} } } }
}

resource "anthropic_beta_vault_credential" "example" {
  auth = {
    environment_variable = {
      networking = { unrestricted = {} }
    }
  }
}`,
			want: []string{
				"2: Networking is `unrestricted`, so the agent can send data to any host.",
				"8: Networking is `unrestricted`, so the secret can be sent to any host.",
			},
		},
		{
			name: "limited, unset, and self-hosted",
			content: `
resource "anthropic_beta_environment" "limited" {
  config = {
    cloud = {
      networking = {
        limited      = { allowed_hosts = ["api.example.com"] }
        unrestricted = null
      }
    }
  }
}

resource "anthropic_beta_environment" "self_hosted" {
  config = { self_hosted = {} }
}

resource "anthropic_beta_environment" "unset" {}`,
		},
	})
}
