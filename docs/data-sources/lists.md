---
page_title: "sequenzy_lists Data Source - Sequenzy"
subcategory: ""
description: |-
  Lists all subscriber lists in the Sequenzy workspace.
---

# sequenzy_lists (Data Source)

Lists all subscriber lists in the Sequenzy workspace via `GET /api/v1/lists`.

## Example Usage

```hcl
data "sequenzy_lists" "all" {}

output "list_ids" {
  value = [for l in data.sequenzy_lists.all.lists : l.id]
}
```

## Schema

### Read-Only

- `lists` (Attributes List) Subscriber lists in the workspace:
  - `id` (String) Unique identifier of the list.
  - `name` (String) Display name of the list.
  - `description` (String) Optional description of the list.
  - `is_private` (Boolean) Whether the list is hidden from subscriber preference centers.
  - `allow_member_unsubscribe` (Boolean) Whether members can unsubscribe individually.
  - `unsubscribe_list_only` (Boolean) Whether unsubscribing removes the contact from this list only.
  - `subscriber_count` (Number) Total number of subscribers in the list.
  - `active_subscriber_count` (Number) Number of active subscribed contacts in the list.
  - `created_at` (String) Timestamp when the list was created.
