package rules

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

const docsURL = "https://github.com/SetagGnaw/tflint-ruleset-anthropic/blob/main/docs/rules/"

// eachElement is a path segment for find that matches every element of a list.
const eachElement = "*"

// docsLink returns the documentation URL of a rule.
func docsLink(ruleName string) string {
	return docsURL + ruleName + ".md"
}

// resourceAttributes returns the bodies of all resources of a type, with the
// named top-level attributes.
func resourceAttributes(runner tflint.Runner, resourceType string, names ...string) ([]hclext.Attributes, error) {
	schema := &hclext.BodySchema{}
	for _, name := range names {
		schema.Attributes = append(schema.Attributes, hclext.AttributeSchema{Name: name})
	}

	content, err := runner.GetResourceContent(resourceType, schema, nil)
	if err != nil {
		return nil, err
	}

	bodies := make([]hclext.Attributes, 0, len(content.Blocks))
	for _, block := range content.Blocks {
		bodies = append(bodies, block.Body.Attributes)
	}
	return bodies, nil
}

// attribute returns the value of a key in an object expression. The provider
// uses nested attributes (`config = { cloud = {} }`) rather than blocks, so
// TFLint's schema cannot reach them. It reports false if the key is absent or
// null, or if the expression is not written as an object, such as `var.config`.
func attribute(expr hcl.Expression, name string) (hcl.Expression, bool) {
	pairs, diags := hcl.ExprMap(expr)
	if diags.HasErrors() {
		return nil, false
	}
	for _, pair := range pairs {
		if key, ok := staticString(pair.Key); ok && key == name {
			return pair.Value, !isNull(pair.Value)
		}
	}
	return nil, false
}

// find returns the expressions at a path of nested attributes.
func find(expr hcl.Expression, path ...string) []hcl.Expression {
	if len(path) == 0 {
		return []hcl.Expression{expr}
	}

	if path[0] == eachElement {
		elements, diags := hcl.ExprList(expr)
		if diags.HasErrors() {
			return nil
		}
		var found []hcl.Expression
		for _, element := range elements {
			found = append(found, find(element, path[1:]...)...)
		}
		return found
	}

	value, ok := attribute(expr, path[0])
	if !ok {
		return nil
	}
	return find(value, path[1:]...)
}

// staticValue returns the value of an expression that has no references and no
// function calls.
func staticValue(expr hcl.Expression) (cty.Value, bool) {
	value, diags := expr.Value(&hcl.EvalContext{})
	if diags.HasErrors() || !value.IsWhollyKnown() {
		return cty.NilVal, false
	}
	return value, true
}

// staticString is staticValue for strings.
func staticString(expr hcl.Expression) (string, bool) {
	value, ok := staticValue(expr)
	if !ok || value.IsNull() || value.Type() != cty.String {
		return "", false
	}
	return value.AsString(), true
}

// isNull reports whether an expression is a literal null, which Terraform
// treats as an attribute that is not set.
func isNull(expr hcl.Expression) bool {
	value, ok := staticValue(expr)
	return ok && value.IsNull()
}

// knownValue evaluates an expression, including its variables, as the given
// type. It reports false if the value is null, not known until apply, or of
// another type.
func knownValue(runner tflint.Runner, expr hcl.Expression, wantType cty.Type) (cty.Value, bool, error) {
	var value cty.Value
	if err := runner.EvaluateExpr(expr, &value, nil); err != nil {
		return cty.NilVal, false, err
	}
	value, _ = value.Unmark()
	value, err := convert.Convert(value, wantType)
	if err != nil || !value.IsKnown() || value.IsNull() {
		return cty.NilVal, false, nil
	}
	return value, true, nil
}
