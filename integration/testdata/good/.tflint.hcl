plugin "terraform" {
  enabled = false
}

plugin "anthropic" {
  enabled = true
}

rule "anthropic_unrestricted_networking" {
  enabled = true
}
