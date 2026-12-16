---
page_title: "sequenzy_transactional_template Resource - Sequenzy"
subcategory: ""
description: |-
  Manages a Sequenzy saved transactional email template.
---

# sequenzy_transactional_template (Resource)

Manages a Sequenzy saved transactional email template via `/api/v1/transactional`.

## Example Usage

```hcl
resource "sequenzy_transactional_template" "password_reset" {
  name         = "Password Reset"
  slug         = "password-reset"
  subject      = "Reset your password, {{firstName}}"
  preview_text = "This reset link expires in 30 minutes"
  html         = "<p>Hi {{firstName}}, reset your password <a href=\"{{resetUrl}}\">here</a>.</p>"
  enabled      = true
  labels       = ["auth"]
}
```

## Schema

### Required

- `name` (String) Display name of the transactional email template.
- `subject` (String) Email subject line (supports Sequenzy template variables such as `{{firstName}}`).
- `html` (String) Raw HTML body content for the transactional email template.

### Optional

- `slug` (String) Unique API slug used when sending this template. Generated from `name` if omitted. Changing `slug` forces replacement.
- `preview_text` (String) Optional inbox preview/preheader text.
- `enabled` (Boolean) Whether the transactional template is enabled for sending. Defaults to `true`.
- `labels` (Set of String) Optional set of label names applied to the template.

### Read-Only

- `id` (String) Unique identifier of the transactional email template.
- `email_id` (String) Identifier of the linked Sequenzy email content record.
- `managed_by` (String) Management mode of the template (`template` or `code`).
- `variables` (List of String) Template variable names automatically extracted by Sequenzy.
- `created_at` (String) Timestamp when the transactional template was created.
- `updated_at` (String) Timestamp when the transactional template was last updated.

## Import

Transactional templates can be imported using their template ID or slug:

```bash
terraform import sequenzy_transactional_template.password_reset password-reset
```
