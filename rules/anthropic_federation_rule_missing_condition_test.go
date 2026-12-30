package rules

import "testing"

func TestAnthropicFederationRuleMissingCondition(t *testing.T) {
	const message = "`match` does not restrict the external identity."

	runCases(t, NewAnthropicFederationRuleMissingConditionRule(), []ruleCase{
		{
			name: "audience only",
			content: `
resource "anthropic_federation_rule" "example" {
  match = { audience = "https://api.anthropic.com" }
}`,
			want: []string{"2: " + message},
		},
		{
			name: "conditions without effect",
			content: `
variable "subject" {
  default = "*"
}

resource "anthropic_federation_rule" "example" {
  match = {
    subject_prefix = var.subject
    claims         = { iss = "https://token.actions.githubusercontent.com" }
    condition      = "true"
  }
}

resource "anthropic_federation_rule" "empty" {
  match = { subject_prefix = "", claims = {}, condition = null }
}`,
			want: []string{"6: " + message, "14: " + message},
		},
		{
			name: "one effective condition",
			content: `
resource "anthropic_federation_rule" "subject" {
  match = { subject_prefix = "repo:my-org/my-repo:*" }
}

resource "anthropic_federation_rule" "claims" {
  match = { subject_prefix = "*", claims = { repository_id = "123456789" } }
}

resource "anthropic_federation_rule" "condition" {
  match = { condition = "claims.run_attempt == 1" }
}`,
		},
		{
			name: "unknown values",
			content: `
variable "value" {}

resource "anthropic_federation_rule" "match" {
  match = var.value
}

resource "anthropic_federation_rule" "subject" {
  match = { subject_prefix = var.value }
}

resource "anthropic_federation_rule" "claims" {
  match = { claims = var.value }
}`,
		},
	})
}
