package rules

import (
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// AnthropicFederationRuleMissingConditionRule checks for federation rules whose
// `match` does not restrict which identities can get a token.
type AnthropicFederationRuleMissingConditionRule struct {
	tflint.DefaultRule
}

// NewAnthropicFederationRuleMissingConditionRule returns a new rule.
func NewAnthropicFederationRuleMissingConditionRule() *AnthropicFederationRuleMissingConditionRule {
	return &AnthropicFederationRuleMissingConditionRule{}
}

// Name returns the rule name.
func (r *AnthropicFederationRuleMissingConditionRule) Name() string {
	return "anthropic_federation_rule_missing_condition"
}

// Enabled returns whether the rule is enabled by default.
func (r *AnthropicFederationRuleMissingConditionRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *AnthropicFederationRuleMissingConditionRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule documentation link.
func (r *AnthropicFederationRuleMissingConditionRule) Link() string {
	return docsLink(r.Name())
}

// Check reports federation rules without an effective `subject_prefix`,
// `claims`, or `condition`.
func (r *AnthropicFederationRuleMissingConditionRule) Check(runner tflint.Runner) error {
	bodies, err := resourceAttributes(runner, "anthropic_federation_rule", "match")
	if err != nil {
		return err
	}

	for _, body := range bodies {
		match, ok := body["match"]
		if !ok {
			continue
		}
		// The keys cannot be read if the object is not written out, as in `match = var.match`.
		if _, diags := hcl.ExprMap(match.Expr); diags.HasErrors() {
			continue
		}

		restricted, err := restrictsIdentity(runner, match.Expr)
		if err != nil {
			return err
		}
		if restricted {
			continue
		}
		if err := runner.EmitIssue(
			r,
			"`match` does not restrict the external identity. Set `subject_prefix` to more than a wildcard, `claims` to more than `iss`, or `condition` to an expression that is not always true.",
			match.Expr.Range(),
		); err != nil {
			return err
		}
	}
	return nil
}

// restrictsIdentity reports whether any condition in `match` is effective. A
// condition whose value is not known counts as effective.
func restrictsIdentity(runner tflint.Runner, match hcl.Expression) (bool, error) {
	if claims, ok := attribute(match, "claims"); ok && restrictsClaims(claims) {
		return true, nil
	}

	// Each function reports whether a known value has no effect.
	noEffect := map[string]func(string) bool{
		"subject_prefix": func(value string) bool { return strings.Trim(value, "*") == "" },
		"condition":      func(value string) bool { return strings.TrimSpace(value) == "true" },
	}
	for name, isNoEffect := range noEffect {
		expr, ok := attribute(match, name)
		if !ok {
			continue
		}
		value, known, err := knownValue(runner, expr, cty.String)
		if err != nil {
			return false, err
		}
		if !known || !isNoEffect(value.AsString()) {
			return true, nil
		}
	}
	return false, nil
}

// restrictsClaims reports whether `claims` has any key other than `iss`, which
// only repeats the issuer.
func restrictsClaims(claims hcl.Expression) bool {
	pairs, diags := hcl.ExprMap(claims)
	if diags.HasErrors() {
		return true
	}
	for _, pair := range pairs {
		if key, ok := staticString(pair.Key); !ok || key != "iss" {
			return true
		}
	}
	return false
}
