package rules

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// AnthropicHardcodedSecretRule checks for credentials written as plain text in the
// provider block or in write-only arguments.
type AnthropicHardcodedSecretRule struct {
	tflint.DefaultRule
}

// NewAnthropicHardcodedSecretRule returns a new rule.
func NewAnthropicHardcodedSecretRule() *AnthropicHardcodedSecretRule {
	return &AnthropicHardcodedSecretRule{}
}

// Name returns the rule name.
func (r *AnthropicHardcodedSecretRule) Name() string {
	return "anthropic_hardcoded_secret"
}

// Enabled returns whether the rule is enabled by default.
func (r *AnthropicHardcodedSecretRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *AnthropicHardcodedSecretRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule documentation link.
func (r *AnthropicHardcodedSecretRule) Link() string {
	return docsLink(r.Name())
}

// Check reports secrets that are string literals.
func (r *AnthropicHardcodedSecretRule) Check(runner tflint.Runner) error {
	if err := r.checkProvider(runner); err != nil {
		return err
	}

	for _, argument := range writeOnlyArguments {
		uses, err := argument.uses(runner)
		if err != nil {
			return err
		}
		for _, use := range uses {
			name, value := argument.name, use.value
			if name == "headers_wo" {
				// Other headers are often not secret.
				var ok bool
				if value, ok = attribute(value, "authorization"); !ok {
					continue
				}
				name = "headers_wo.authorization"
			}
			if err := r.checkSecret(runner, name, value); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *AnthropicHardcodedSecretRule) checkProvider(runner tflint.Runner) error {
	names := []string{"api_key", "auth_token"}
	schema := &hclext.BodySchema{}
	for _, name := range names {
		schema.Attributes = append(schema.Attributes, hclext.AttributeSchema{Name: name})
	}

	content, err := runner.GetProviderContent("anthropic", schema, nil)
	if err != nil {
		return err
	}
	for _, block := range content.Blocks {
		for _, name := range names {
			attr, ok := block.Body.Attributes[name]
			if !ok {
				continue
			}
			if err := r.checkSecret(runner, name, attr.Expr); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *AnthropicHardcodedSecretRule) checkSecret(runner tflint.Runner, name string, expr hcl.Expression) error {
	if value, ok := staticString(expr); !ok || value == "" {
		return nil
	}
	return runner.EmitIssue(
		r,
		fmt.Sprintf("`%s` is hardcoded. Pass it through a variable declared with `ephemeral = true`, or an environment variable.", name),
		expr.Range(),
	)
}
