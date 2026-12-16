---
page_title: "sequenzy_transactional_templates Data Source - Sequenzy"
subcategory: ""
description: |-
  Lists saved transactional email templates in the Sequenzy workspace.
---

# sequenzy_transactional_templates (Data Source)

Lists saved transactional email templates in the Sequenzy workspace via `GET /api/v1/transactional`.

## Example Usage

```hcl
data "sequenzy_transactional_templates" "active" {
  status = "active"
  label  = "auth"
}

output "slugs" {
  value = [for t in data.sequenzy_transactional_templates.active.templates : t.slug]
}
```

## Schema

### Optional

- `search` (String) Search filter matching name, slug, or subject.
- `status` (String) Filter by status: `all`, `active`, or `disabled`.
- `label` (String) Filter by label name.

### Read-Only

- `templates` (Attributes List) Transactional email templates returned by Sequenzy:
  - `id` (String) Unique identifier of the transactional email template.
  - `name` (String) Display name of the template.
  - `slug` (String) Unique API slug of the template.
  - `email_id` (String) Identifier of the linked email body record.
  - `subject` (String) Subject line of the transactional email.
  - `email_preset` (String) Derived email preset (`branded` or `plain`).
  - `enabled` (Boolean) Whether sending is enabled for this template.
  - `managed_by` (String) Management mode (`template` or `code`).
  - `labels` (List of String) Labels attached to the template.
  - `created_at` (String) Timestamp when the template was created.
  - `updated_at` (String) Timestamp when the template was last updated.
