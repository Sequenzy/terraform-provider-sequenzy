---
page_title: "sequenzy_templates Data Source - Sequenzy"
subcategory: ""
description: |-
  Lists email templates in the Sequenzy workspace.
---

# sequenzy_templates (Data Source)

Lists email templates in the Sequenzy workspace via `GET /api/v1/templates`.

## Example Usage

```hcl
data "sequenzy_templates" "reusable" {
  is_template = true
  label       = "onboarding"
}

output "template_ids" {
  value = [for t in data.sequenzy_templates.reusable.templates : t.id]
}
```

## Schema

### Optional

- `is_template` (Boolean) Filter for reusable templates (`true`) or non-template email records (`false`).
- `label` (String) Filter by label name.

### Read-Only

- `templates` (Attributes List) Email templates returned by Sequenzy:
  - `id` (String) Unique identifier of the email template.
  - `name` (String) Display name of the template.
  - `subject` (String) Subject line of the template.
  - `preview_text` (String) Optional preview/preheader text.
  - `email_preset` (String) Email preset (`branded` or `plain`).
  - `labels` (List of String) Labels attached to the template.
  - `is_template` (Boolean) Whether this record is marked as a reusable template.
  - `created_at` (String) Timestamp when the template was created.
  - `updated_at` (String) Timestamp when the template was last updated.
