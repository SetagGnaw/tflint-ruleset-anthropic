package rules

import "testing"

func TestAnthropicBetaTypeSuperseded(t *testing.T) {
	runCases(t, NewAnthropicBetaTypeSupersededRule(), []ruleCase{
		{
			name: "superseded resource",
			content: `
resource "anthropic_beta_rbac_group" "example" {
  name = "research"
}`,
			want: []string{"1: `anthropic_beta_rbac_group` is superseded by `anthropic_rbac_group`. Add a `moved` block"},
		},
		{
			name: "superseded data source",
			content: `
data "anthropic_beta_skills" "example" {}`,
			want: []string{"1: `anthropic_beta_skills` is superseded by `anthropic_skills`."},
		},
		{
			name: "current types",
			content: `
resource "anthropic_rbac_group" "example" {
  name = "research"
}

data "anthropic_skills" "example" {}`,
		},
		{
			name: "beta types without an equivalent",
			content: `
resource "anthropic_beta_agent" "example" {}

resource "anthropic_beta_workspace" "example" {}

data "anthropic_beta_workspaces" "example" {}`,
		},
	})
}
