package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// AnthropicUnrestrictedNetworkingRule checks for environments and vault credentials
// that can reach any host.
type AnthropicUnrestrictedNetworkingRule struct {
	tflint.DefaultRule
}

// NewAnthropicUnrestrictedNetworkingRule returns a new rule.
func NewAnthropicUnrestrictedNetworkingRule() *AnthropicUnrestrictedNetworkingRule {
	return &AnthropicUnrestrictedNetworkingRule{}
}

// Name returns the rule name.
func (r *AnthropicUnrestrictedNetworkingRule) Name() string {
	return "anthropic_unrestricted_networking"
}

// Enabled returns whether the rule is enabled by default.
func (r *AnthropicUnrestrictedNetworkingRule) Enabled() bool {
	return false
}

// Severity returns the rule severity.
func (r *AnthropicUnrestrictedNetworkingRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule documentation link.
func (r *AnthropicUnrestrictedNetworkingRule) Link() string {
	return docsLink(r.Name())
}

// networkPolicies lists the network policies that can be unrestricted.
var networkPolicies = []struct {
	resourceType string
	root         string
	path         []string
	risk         string
}{
	{"anthropic_beta_environment", "config", []string{"cloud", "networking", "unrestricted"}, "the agent can send data to any host"},
	{"anthropic_beta_vault_credential", "auth", []string{"environment_variable", "networking", "unrestricted"}, "the secret can be sent to any host"},
}

// Check reports network policies that are `unrestricted`.
func (r *AnthropicUnrestrictedNetworkingRule) Check(runner tflint.Runner) error {
	for _, policy := range networkPolicies {
		bodies, err := resourceAttributes(runner, policy.resourceType, policy.root)
		if err != nil {
			return err
		}
		for _, body := range bodies {
			root, ok := body[policy.root]
			if !ok {
				continue
			}
			for _, unrestricted := range find(root.Expr, policy.path...) {
				if err := runner.EmitIssue(
					r,
					fmt.Sprintf("Networking is `unrestricted`, so %s. Use `limited` with `allowed_hosts`.", policy.risk),
					unrestricted.Range(),
				); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
