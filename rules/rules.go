// Package rules contains the TFLint rules for the Anthropic Terraform provider.
package rules

import "github.com/terraform-linters/tflint-plugin-sdk/tflint"

// All returns every rule in the ruleset. Register new rules here.
func All() []tflint.Rule {
	return []tflint.Rule{
		NewAnthropicBetaTypeSupersededRule(),
		NewAnthropicEnvironmentPackagesBlockedRule(),
		NewAnthropicFederationRuleMissingConditionRule(),
		NewAnthropicHardcodedSecretRule(),
		NewAnthropicProviderUnofficialSourceRule(),
		NewAnthropicUnrestrictedNetworkingRule(),
		NewAnthropicWriteOnlyVersionMissingRule(),
	}
}
