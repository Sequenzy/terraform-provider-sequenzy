terraform {
  required_providers {
    sequenzy = {
      source  = "Sequenzy/sequenzy"
      version = "~> 1.0"
    }
  }
}

provider "sequenzy" {
  # Configure via SEQUENZY_API_KEY or set api_key explicitly.
  # base_url defaults to "https://api.sequenzy.com/api/v1".
}

resource "sequenzy_list" "newsletter" {
  name                     = "Product Newsletter"
  description              = "Weekly product updates"
  is_private               = false
  allow_member_unsubscribe = true
  unsubscribe_list_only    = false
}

resource "sequenzy_tag" "vip" {
  name  = "vip-customer"
  color = "indigo"
}

resource "sequenzy_webhook" "events" {
  name   = "Delivery Events"
  url    = "https://hooks.example.com/sequenzy"
  events = ["email.delivered", "email.bounced", "email.complained"]
  status = "enabled"
}

resource "sequenzy_transactional_template" "password_reset" {
  name         = "Password Reset"
  slug         = "password-reset"
  subject      = "Reset your password"
  preview_text = "This link expires in 30 minutes"
  html         = "<p>Hi {{firstName}}, click <a href=\"{{resetUrl}}\">here</a> to reset your password.</p>"
  enabled      = true
  labels       = ["auth"]
}

data "sequenzy_lists" "all" {}

data "sequenzy_templates" "reusable" {
  is_template = true
}
