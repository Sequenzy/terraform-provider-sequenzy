# Terraform Provider for Sequenzy

Official Terraform provider for managing [Sequenzy](https://sequenzy.com) email marketing and transactional messaging resources using the Sequenzy v1 API (`https://api.sequenzy.com/api/v1`).

## Features

- **Managed Resources (Full CRUD + Import)**
  - `sequenzy_list` — Subscriber lists (`/api/v1/lists`)
  - `sequenzy_tag` — Tag definitions (`/api/v1/tags`)
  - `sequenzy_webhook` — Outbound webhook endpoints (`/api/v1/webhooks`)
  - `sequenzy_transactional_template` — Saved transactional email templates (`/api/v1/transactional`)
- **Data Sources**
  - `sequenzy_lists` — Query workspace subscriber lists
  - `sequenzy_tags` — Query workspace tag definitions
  - `sequenzy_templates` — Query email templates (`/api/v1/templates`)
  - `sequenzy_transactional_templates` — Query transactional templates (`/api/v1/transactional`)

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0 (Plugin Protocol v6)
- [Go](https://go.dev/doc/install) >= 1.25 (for building from source)
- A Sequenzy API key (`seq_live_...` or `seq_user_...`)

## Usage

```hcl
terraform {
  required_providers {
    sequenzy = {
      source  = "Sequenzy/sequenzy"
      version = "~> 1.0"
    }
  }
}

provider "sequenzy" {
  # Or set the SEQUENZY_API_KEY environment variable
  api_key = var.sequenzy_api_key
}

resource "sequenzy_list" "newsletter" {
  name                     = "Product Newsletter"
  description              = "Weekly product updates"
  allow_member_unsubscribe = true
}

resource "sequenzy_tag" "vip" {
  name  = "vip-customer"
  color = "amber"
}

resource "sequenzy_webhook" "delivery_events" {
  name   = "Delivery Events"
  url    = "https://hooks.example.com/sequenzy"
  events = ["email.delivered", "email.bounced", "email.complained"]
}

resource "sequenzy_transactional_template" "welcome" {
  name    = "Welcome Email"
  slug    = "welcome-email"
  subject = "Welcome to Acme, {{firstName}}"
  html    = "<p>Hi {{firstName}}, thanks for signing up.</p>"
  enabled = true
}
```

## Security

- Authenticates using `Authorization: Bearer <api_key>` over HTTPS.
- HTTP redirects are explicitly blocked so Bearer credentials are never forwarded across hosts.
- Outbound webhook signing secrets (`signing_secret`) and `api_key` are marked `sensitive`.

## Local Development

```bash
go vet ./...
go test -v ./...
go build ./...
```

## License

MIT — see [LICENSE](./LICENSE).
