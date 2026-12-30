package rules

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// writeOnlyArgument is an argument that Terraform sends to the API but never
// stores. Each one has a companion argument with the suffix `_version`.
type writeOnlyArgument struct {
	resourceType string
	// parent is the path of the object that holds the argument. It is empty for
	// a top-level argument.
	parent []string
	name   string
}

// writeOnlyArguments lists every write-only argument in the provider.
var writeOnlyArguments = []writeOnlyArgument{
	{"anthropic_beta_deployment", []string{"resources", eachElement, "github_repository"}, "authorization_token_wo"},
	{"anthropic_beta_telemetry_destination", nil, "headers_wo"},
	{"anthropic_beta_vault_credential", []string{"auth", "environment_variable"}, "secret_value_wo"},
	{"anthropic_beta_vault_credential", []string{"auth", "mcp_oauth"}, "access_token_wo"},
	{"anthropic_beta_vault_credential", []string{"auth", "mcp_oauth", "refresh"}, "refresh_token_wo"},
	{"anthropic_beta_vault_credential", []string{"auth", "mcp_oauth", "refresh", "token_endpoint_auth", "client_secret_basic"}, "client_secret_wo"},
	{"anthropic_beta_vault_credential", []string{"auth", "mcp_oauth", "refresh", "token_endpoint_auth", "client_secret_post"}, "client_secret_wo"},
	{"anthropic_beta_vault_credential", []string{"auth", "static_bearer"}, "token_wo"},
	{"anthropic_telemetry_destination", nil, "headers_wo"},
}

// writeOnlyUse is one place where a configuration sets a write-only argument.
type writeOnlyUse struct {
	value      hcl.Expression
	hasVersion bool
}

// versionName returns the name of the argument's companion.
func (a writeOnlyArgument) versionName() string {
	return a.name + "_version"
}

// uses returns every place where the configuration sets the argument.
func (a writeOnlyArgument) uses(runner tflint.Runner) ([]writeOnlyUse, error) {
	if len(a.parent) == 0 {
		return a.topLevelUses(runner)
	}

	bodies, err := resourceAttributes(runner, a.resourceType, a.parent[0])
	if err != nil {
		return nil, err
	}

	var uses []writeOnlyUse
	for _, body := range bodies {
		root, ok := body[a.parent[0]]
		if !ok {
			continue
		}
		for _, parent := range find(root.Expr, a.parent[1:]...) {
			value, ok := attribute(parent, a.name)
			if !ok {
				continue
			}
			_, hasVersion := attribute(parent, a.versionName())
			uses = append(uses, writeOnlyUse{value, hasVersion})
		}
	}
	return uses, nil
}

func (a writeOnlyArgument) topLevelUses(runner tflint.Runner) ([]writeOnlyUse, error) {
	bodies, err := resourceAttributes(runner, a.resourceType, a.name, a.versionName())
	if err != nil {
		return nil, err
	}

	var uses []writeOnlyUse
	for _, body := range bodies {
		argument, ok := body[a.name]
		if !ok || isNull(argument.Expr) {
			continue
		}
		version, ok := body[a.versionName()]
		uses = append(uses, writeOnlyUse{argument.Expr, ok && !isNull(version.Expr)})
	}
	return uses, nil
}
