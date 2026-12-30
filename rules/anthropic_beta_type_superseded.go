package rules

import (
	"fmt"
	"strings"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// AnthropicBetaTypeSupersededRule checks for beta types that have an equivalent
// type without the `beta_` prefix.
type AnthropicBetaTypeSupersededRule struct {
	tflint.DefaultRule
}

// NewAnthropicBetaTypeSupersededRule returns a new rule.
func NewAnthropicBetaTypeSupersededRule() *AnthropicBetaTypeSupersededRule {
	return &AnthropicBetaTypeSupersededRule{}
}

// Name returns the rule name.
func (r *AnthropicBetaTypeSupersededRule) Name() string {
	return "anthropic_beta_type_superseded"
}

// Enabled returns whether the rule is enabled by default.
func (r *AnthropicBetaTypeSupersededRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *AnthropicBetaTypeSupersededRule) Severity() tflint.Severity {
	return tflint.NOTICE
}

// Link returns the rule documentation link.
func (r *AnthropicBetaTypeSupersededRule) Link() string {
	return docsLink(r.Name())
}

// supersededTypes maps a block type to the beta types that can be replaced
// without losing arguments. `anthropic_beta_workspace` is not listed because
// `anthropic_workspace` has no `inference_data_privacy`.
var supersededTypes = map[string][]string{
	"resource": {
		"anthropic_beta_rbac_group",
		"anthropic_beta_rbac_group_member",
		"anthropic_beta_skill",
		"anthropic_beta_telemetry_destination",
	},
	"data": {
		"anthropic_beta_effective_spend_limits",
		"anthropic_beta_rbac_group",
		"anthropic_beta_rbac_groups",
		"anthropic_beta_rbac_role",
		"anthropic_beta_rbac_role_permissions",
		"anthropic_beta_rbac_roles",
		"anthropic_beta_skill",
		"anthropic_beta_skills",
		"anthropic_beta_telemetry_destination",
		"anthropic_beta_telemetry_destinations",
	},
}

// Check reports resources and data sources that use a superseded beta type.
func (r *AnthropicBetaTypeSupersededRule) Check(runner tflint.Runner) error {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{Type: "resource", LabelNames: []string{"type", "name"}, Body: &hclext.BodySchema{}},
			{Type: "data", LabelNames: []string{"type", "name"}, Body: &hclext.BodySchema{}},
		},
	}, nil)
	if err != nil {
		return err
	}

	for _, block := range content.Blocks {
		for _, betaType := range supersededTypes[block.Type] {
			if block.Labels[0] != betaType {
				continue
			}

			newType := strings.Replace(betaType, "anthropic_beta_", "anthropic_", 1)
			message := fmt.Sprintf("`%s` is superseded by `%s`.", betaType, newType)
			if block.Type == "resource" {
				message += " Add a `moved` block when you switch, or Terraform plans to destroy and recreate the resource."
			}
			if err := runner.EmitIssue(r, message, block.LabelRanges[0]); err != nil {
				return err
			}
		}
	}
	return nil
}
