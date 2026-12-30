package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// AnthropicWriteOnlyVersionMissingRule checks for write-only arguments without
// their `_version` companion.
type AnthropicWriteOnlyVersionMissingRule struct {
	tflint.DefaultRule
}

// NewAnthropicWriteOnlyVersionMissingRule returns a new rule.
func NewAnthropicWriteOnlyVersionMissingRule() *AnthropicWriteOnlyVersionMissingRule {
	return &AnthropicWriteOnlyVersionMissingRule{}
}

// Name returns the rule name.
func (r *AnthropicWriteOnlyVersionMissingRule) Name() string {
	return "anthropic_write_only_version_missing"
}

// Enabled returns whether the rule is enabled by default.
func (r *AnthropicWriteOnlyVersionMissingRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *AnthropicWriteOnlyVersionMissingRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule documentation link.
func (r *AnthropicWriteOnlyVersionMissingRule) Link() string {
	return docsLink(r.Name())
}

// Check reports write-only arguments whose changes Terraform cannot detect.
func (r *AnthropicWriteOnlyVersionMissingRule) Check(runner tflint.Runner) error {
	for _, argument := range writeOnlyArguments {
		uses, err := argument.uses(runner)
		if err != nil {
			return err
		}
		for _, use := range uses {
			if use.hasVersion {
				continue
			}
			if err := runner.EmitIssue(
				r,
				fmt.Sprintf("`%s` is set without `%s`. Terraform cannot detect a new value, so it does not send a rotated secret.", argument.name, argument.versionName()),
				use.value.Range(),
			); err != nil {
				return err
			}
		}
	}
	return nil
}
