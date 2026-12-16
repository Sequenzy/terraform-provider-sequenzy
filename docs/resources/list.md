---
page_title: "sequenzy_list Resource - Sequenzy"
subcategory: ""
description: |-
  Manages a Sequenzy subscriber list.
---

# sequenzy_list (Resource)

Manages a Sequenzy subscriber list via `/api/v1/lists`.

## Example Usage

```hcl
resource "sequenzy_list" "newsletter" {
  name                     = "Product Newsletter"
  description              = "Weekly product updates"
  is_private               = false
  allow_member_unsubscribe = true
  unsubscribe_list_only    = false
}
```

## Schema

### Required

- `name` (String) Display name of the subscriber list.

### Optional

- `description` (String) Optional description of the subscriber list.
- `is_private` (Boolean) Whether the list is hidden from subscriber preference centers. Defaults to `false`.
- `allow_member_unsubscribe` (Boolean) Whether members can unsubscribe from this list individually in preference centers. Defaults to `false`.
- `unsubscribe_list_only` (Boolean) Whether unsubscribing from emails sent to this list removes the subscriber from this list only instead of globally. Defaults to `false`.

### Read-Only

- `id` (String) Unique identifier of the list.
- `created_at` (String) Timestamp when the list was created.

## Import

Lists can be imported using their list ID:

```bash
terraform import sequenzy_list.newsletter lst_0123456789abcdef
```
