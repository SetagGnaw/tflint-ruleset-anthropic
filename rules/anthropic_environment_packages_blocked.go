package rules

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// AnthropicEnvironmentPackagesBlockedRule checks for environments that install
// packages while their network policy blocks the package registries.
type AnthropicEnvironmentPackagesBlockedRule struct {
	tflint.DefaultRule
}

// NewAnthropicEnvironmentPackagesBlockedRule returns a new rule.
func NewAnthropicEnvironmentPackagesBlockedRule() *AnthropicEnvironmentPackagesBlockedRule {
	return &AnthropicEnvironmentPackagesBlockedRule{}
}

// Name returns the rule name.
func (r *AnthropicEnvironmentPackagesBlockedRule) Name() string {
	return "anthropic_environment_packages_blocked"
}

// Enabled returns whether the rule is enabled by default.
func (r *AnthropicEnvironmentPackagesBlockedRule) Enabled() bool {
	return true
}

// Severity returns the rule severity.
func (r *AnthropicEnvironmentPackagesBlockedRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Link returns the rule documentation link.
func (r *AnthropicEnvironmentPackagesBlockedRule) Link() string {
	return docsLink(r.Name())
}

// packageManagers are the arguments of `config.cloud.packages` that list packages.
var packageManagers = []string{"apt", "cargo", "gem", "go", "npm", "pip"}

// Check reports environments with packages under limited networking that do not
// set `allow_package_managers` to true.
func (r *AnthropicEnvironmentPackagesBlockedRule) Check(runner tflint.Runner) error {
	bodies, err := resourceAttributes(runner, "anthropic_beta_environment", "config")
	if err != nil {
		return err
	}

	for _, body := range bodies {
		config, ok := body["config"]
		if !ok {
			continue
		}
		for _, cloud := range find(config.Expr, "cloud") {
			if !installsPackages(cloud) {
				continue
			}
			for _, limited := range find(cloud, "networking", "limited") {
				if err := r.checkNetworking(runner, limited); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (r *AnthropicEnvironmentPackagesBlockedRule) checkNetworking(runner tflint.Runner, limited hcl.Expression) error {
	const message = "`packages` needs `allow_package_managers = true` under `limited` networking. The API requires it."

	// The keys cannot be read if the object is not written out, as in `limited = var.limited`.
	if _, diags := hcl.ExprMap(limited); diags.HasErrors() {
		return nil
	}

	allow, ok := attribute(limited, "allow_package_managers")
	if !ok {
		return runner.EmitIssue(r, message, limited.Range())
	}
	allowed, ok, err := knownValue(runner, allow, cty.Bool)
	if err != nil || !ok || allowed.True() {
		return err
	}
	return runner.EmitIssue(r, message, allow.Range())
}

// installsPackages reports whether a cloud environment lists any package.
func installsPackages(cloud hcl.Expression) bool {
	for _, manager := range packageManagers {
		for _, list := range find(cloud, "packages", manager) {
			packages, diags := hcl.ExprList(list)
			if diags.HasErrors() || len(packages) > 0 {
				return true
			}
		}
	}
	return false
}
