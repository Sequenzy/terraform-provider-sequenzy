---
page_title: "sequenzy_webhook Resource - Sequenzy"
subcategory: ""
description: |-
  Manages a Sequenzy outbound webhook endpoint.
---

# sequenzy_webhook (Resource)

Manages a Sequenzy outbound webhook endpoint via `/api/v1/webhooks`.

## Example Usage

```hcl
resource "sequenzy_webhook" "delivery_events" {
  name = "Delivery Events"
  url  = "https://hooks.example.com/sequenzy"
  events = [
    "email.sent",
    "email.delivered",
    "email.bounced",
    "email.complained",
  ]
  status = "enabled"
}
```

## Schema

### Required

- `name` (String) Display name of the webhook endpoint (1 to 255 characters).
- `url` (String) HTTPS destination URL that receives signed Sequenzy webhook deliveries.

### Optional

- `events` (Set of String) Event types subscribed by this webhook (for example `email.delivered`, `email.bounced`, `subscriber.created`). When omitted, Sequenzy subscribes to its default event set.
- `status` (String) Delivery status of the webhook endpoint: `enabled` or `disabled`. Defaults to `enabled`.

### Read-Only

- `id` (String) Unique identifier of the outbound webhook endpoint.
- `signing_secret` (String, Sensitive) HMAC signing secret generated on creation. Sequenzy only returns the full secret once upon creation; Terraform preserves it in state across reads and updates.
- `created_at` (String) Timestamp when the webhook endpoint was created.
- `updated_at` (String) Timestamp when the webhook endpoint was last updated.

## Import

Webhooks can be imported using their webhook ID:

```bash
terraform import sequenzy_webhook.delivery_events whk_0123456789abcdef
```

Note: Because Sequenzy only returns `signing_secret` upon initial creation, imported webhooks will have a `null` `signing_secret`.
