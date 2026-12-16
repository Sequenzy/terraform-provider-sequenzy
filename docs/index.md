---
page_title: "Sequenzy Provider"
description: |-
  Manage Sequenzy subscriber lists, tags, outbound webhooks, and transactional email templates.
---

# Sequenzy Provider

The Sequenzy provider manages workspace resources via the Sequenzy v1 REST API (`https://api.sequenzy.com/api/v1`).

## Example Usage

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
  # Can also be set via SEQUENZY_API_KEY
  api_key = var.sequenzy_api_key
}
```

## Schema

### Optional

- `api_key` (String, Sensitive) Sequenzy API key (`seq_live_...` or `seq_user_...`), sent as `Authorization: Bearer <api_key>`. Can also be set via the `SEQUENZY_API_KEY` environment variable.
- `base_url` (String) Base URL for the Sequenzy API v1. Defaults to `https://api.sequenzy.com/api/v1`. Can also be set via the `SEQUENZY_BASE_URL` environment variable.
- `company_id` (String) Optional workspace/company ID sent via the `x-company-id` header when authenticating with a user-scoped (`seq_user_...`) API key. Can also be set via the `SEQUENZY_COMPANY_ID` environment variable.
