package rules

import "testing"

func TestAnthropicProviderUnofficialSource(t *testing.T) {
	runCases(t, NewAnthropicProviderUnofficialSourceRule(), []ruleCase{
		{
			name: "another namespace",
			content: `
terraform {
  required_providers {
    anthropic = {
      source = "example/anthropic"
    }
  }
}`,
			want: []string{"4: `example/anthropic` is not the official Anthropic provider"},
		},
		{
			name: "another namespace under another local name",
			content: `
terraform {
  required_providers {
    claude = {
      source = "registry.terraform.io/example/anthropic"
    }
  }
}`,
			want: []string{"4: `registry.terraform.io/example/anthropic` is not the official"},
		},
		{
			name: "official namespace on another registry",
			content: `
terraform {
  required_providers {
    anthropic = {
      source = "registry.example.com/anthropics/anthropic"
    }
  }
}`,
			want: []string{"4: `registry.example.com/anthropics/anthropic` is not the official"},
		},
		{
			name: "no source",
			content: `
terraform {
  required_providers {
    anthropic = {
      version = "~> 0.5.1"
    }
  }
}`,
			want: []string{"3: `anthropic` has no `source`"},
		},
		{
			name: "official source and other providers",
			content: `
terraform {
  required_providers {
    anthropic = {
      source  = "anthropics/anthropic"
      version = "~> 0.5.1"
    }
    terraform = {
      source = "registry.terraform.io/anthropics/anthropic"
    }
    opentofu = {
      source = "registry.opentofu.org/anthropics/anthropic"
    }
    uppercase = {
      source = "Registry.Terraform.io/Anthropics/Anthropic"
    }
    aws = {
      source = "hashicorp/aws"
    }
    random = {
      version = "~> 3.0"
    }
  }
}`,
		},
	})
}
