package rules

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// AnthropicProviderUnofficialSourceRule checks that the Anthropic provider comes
// from its official source address.
type AnthropicProviderUnofficialSourceRule struct {
	tflint.DefaultRule
}

// NewAnthropicProviderUnofficialSourceRule returns a new rule.
func NewAnthropicProviderUnofficialSourceRule() *AnthropicProviderUnofficialSourceRule {
	return &AnthropicProviderUnofficialSourceRule{}
}

// Name returns the rule name.
func (r *AnthropicProviderUnofficialSourceRule) Name() string {
	return "anthropic_provider_unofficial_source"
}

// Enabled returns whether the rule is enabled by default.
func (r *AnthropicProviderUnofficialSourceRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *AnthropicProviderUnofficialSourceRule) Severity() tflint.Severity {
	return tflint.WARNING
}

// Link returns the rule documentation link.
func (r *AnthropicProviderUnofficialSourceRule) Link() string {
	return docsLink(r.Name())
}

const officialSource = "anthropics/anthropic"

// officialAddresses lists the accepted sources. Another hostname is another
// registry, which could serve a different provider under the same name. Mirrors
// do not need an exception, because they keep the original source address.
var officialAddresses = []string{
	officialSource,
	"registry.terraform.io/" + officialSource,
	"registry.opentofu.org/" + officialSource,
}

// Check reports Anthropic providers in `required_providers` that have another source.
func (r *AnthropicProviderUnofficialSourceRule) Check(runner tflint.Runner) error {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{{
			Type: "terraform",
			Body: &hclext.BodySchema{
				Blocks: []hclext.BlockSchema{{
					Type: "required_providers",
					Body: &hclext.BodySchema{Mode: hclext.SchemaJustAttributesMode},
				}},
			},
		}},
	}, nil)
	if err != nil {
		return err
	}

	for _, terraform := range content.Blocks {
		for _, requiredProviders := range terraform.Body.Blocks {
			for _, provider := range requiredProviders.Body.Attributes {
				if err := r.checkProvider(runner, provider); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (r *AnthropicProviderUnofficialSourceRule) checkProvider(runner tflint.Runner, provider *hclext.Attribute) error {
	if _, diags := hcl.ExprMap(provider.Expr); diags.HasErrors() {
		return nil
	}

	expr, ok := attribute(provider.Expr, "source")
	if !ok {
		if provider.Name != "anthropic" {
			return nil
		}
		return runner.EmitIssue(
			r,
			fmt.Sprintf("`anthropic` has no `source`, so Terraform looks for `hashicorp/anthropic`. The official source is `%s`.", officialSource),
			provider.Expr.Range(),
		)
	}

	source, ok := staticString(expr)
	if !ok {
		return nil
	}
	// A source is `[hostname/]namespace/type`, and is not case-sensitive.
	normalized := strings.ToLower(source)
	isAnthropic := provider.Name == "anthropic" || path.Base(normalized) == "anthropic"
	if !isAnthropic || slices.Contains(officialAddresses, normalized) {
		return nil
	}
	return runner.EmitIssue(
		r,
		fmt.Sprintf("`%s` is not the official Anthropic provider, and could read your Anthropic credentials. The official source is `%s`.", source, officialSource),
		expr.Range(),
	)
}
