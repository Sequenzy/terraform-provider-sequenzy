---
page_title: "sequenzy_tags Data Source - Sequenzy"
subcategory: ""
description: |-
  Lists all tag definitions in the Sequenzy workspace.
---

# sequenzy_tags (Data Source)

Lists all tag definitions in the Sequenzy workspace via `GET /api/v1/tags`.

## Example Usage

```hcl
data "sequenzy_tags" "all" {}

output "tag_names" {
  value = [for t in data.sequenzy_tags.all.tags : t.name]
}
```

## Schema

### Read-Only

- `tags` (Attributes List) Tag definitions in the workspace:
  - `id` (String) Unique identifier of the tag.
  - `name` (String) Normalized tag name.
  - `color` (String) Badge color of the tag.
  - `is_system` (Boolean) Whether this tag is a Sequenzy system tag.
