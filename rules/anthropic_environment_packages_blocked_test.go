package rules

import "testing"

func TestAnthropicEnvironmentPackagesBlocked(t *testing.T) {
	const message = "`packages` needs `allow_package_managers = true`"

	runCases(t, NewAnthropicEnvironmentPackagesBlockedRule(), []ruleCase{
		{
			name: "not set",
			content: `
resource "anthropic_beta_environment" "example" {
  config = {
    cloud = {
      networking = { limited = { allowed_hosts = ["api.example.com"] } }
      packages   = { pip = ["pandas"] }
    }
  }
}`,
			want: []string{"4: " + message},
		},
		{
			name: "false through a variable",
			content: `
variable "allow" {
  default = false
}

resource "anthropic_beta_environment" "example" {
  config = {
    cloud = {
      networking = {
        limited = {
          allow_package_managers = var.allow
        }
      }
      packages = { npm = ["typescript"] }
    }
  }
}`,
			want: []string{"10: " + message},
		},
		{
			name:     "JSON syntax",
			filename: "main.tf.json",
			content: `
{
  "resource": {
    "anthropic_beta_environment": {
      "example": {
        "config": {
          "cloud": {
            "networking": {"limited": {"allow_package_managers": false}},
            "packages": {"pip": ["pandas"]}
          }
        }
      }
    }
  }
}`,
			want: []string{"7: " + message},
		},
		{
			name: "allowed",
			content: `
resource "anthropic_beta_environment" "example" {
  config = {
    cloud = {
      networking = { limited = { allow_package_managers = true } }
      packages   = { pip = ["pandas"] }
    }
  }
}`,
		},
		{
			name: "no packages",
			content: `
resource "anthropic_beta_environment" "example" {
  config = {
    cloud = {
      networking = { limited = {} }
      packages   = { pip = [], npm = null }
    }
  }
}`,
		},
		{
			name: "unrestricted networking",
			content: `
resource "anthropic_beta_environment" "example" {
  config = {
    cloud = {
      networking = { unrestricted = {} }
      packages   = { pip = ["pandas"] }
    }
  }
}`,
		},
		{
			name: "unknown values",
			content: `
variable "allow" {}
variable "limited" {}
variable "config" {}

resource "anthropic_beta_environment" "allow" {
  config = {
    cloud = {
      networking = { limited = { allow_package_managers = var.allow } }
      packages   = { pip = ["pandas"] }
    }
  }
}

resource "anthropic_beta_environment" "limited" {
  config = {
    cloud = {
      networking = { limited = var.limited }
      packages   = { pip = ["pandas"] }
    }
  }
}

resource "anthropic_beta_environment" "config" {
  config = var.config
}`,
		},
	})
}
