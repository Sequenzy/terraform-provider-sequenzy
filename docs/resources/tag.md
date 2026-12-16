---
page_title: "sequenzy_tag Resource - Sequenzy"
subcategory: ""
description: |-
  Manages a Sequenzy tag definition.
---

# sequenzy_tag (Resource)

Manages a Sequenzy tag definition via `/api/v1/tags`.

## Example Usage

```hcl
resource "sequenzy_tag" "vip" {
  name  = "vip-customer"
  color = "amber"
}
```

## Schema

### Required

- `name` (String) Tag name. Use lowercase hyphenated names (e.g., `vip-customer`) to match Sequenzy server normalization.

### Optional

- `color` (String) Badge color for the tag (`gray`, `red`, `orange`, `amber`, `yellow`, `lime`, `green`, `emerald`, `teal`, `cyan`, `sky`, `blue`, `indigo`, `violet`, `purple`, `fuchsia`, `pink`, `rose`). Defaults to `gray`.

### Read-Only

- `id` (String) Unique identifier of the tag.
- `is_system` (Boolean) Whether this tag is a Sequenzy system tag.

## Import

Tags can be imported using their tag ID:

```bash
terraform import sequenzy_tag.vip tag_0123456789abcdef
```
