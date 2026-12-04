# Cleanup tool support

Describes behavior of Bitly's connected tools as exposed when this skill was written. Discover the current host-prefixed tool names and schemas before calling; request JSON responses when supported. None of this establishes live permissions, quotas, concurrency guarantees, or that a write actually succeeded.

| Purpose | Read/action and constraints |
| --- | --- |
| Resolve scope | User-identity, group-list and group-detail reads. Resolve the group from customer selection/context — never default silently to another workspace. |
| Select links | The group link-listing read: required group ID; optional `query`, `tag`, `archived` (on/off/both), `size` (string, max 100), `search_after`. `query` matches title, destination or short URL and needs exact-match verification; follow pagination. |
| Date selection | `created_after`/`created_before` are Unix-seconds strings and reflect creation, not activity — confirm timezone/boundaries. |
| Tag matching | A tag array is AND; for OR, query each tag separately and dedupe. A sample of listed tags doesn't establish full account convention. |
| Inspect link | The link-detail read (by link ID): title, tags, destination, creation metadata, campaign/QR associations, deeplinks, routing where available — verify owning group from the response. A destination-only lookup can't establish metadata or ownership on its own. |
| Activity evidence | The link-analytics read (summary/over_time) for clicks with explicit time range — distinguish unavailable from zero. A ranking alone doesn't prove inactivity. |
| Account capability | The organization-list read for tier, plus entitlement/allowance reads where exposed. Match published redirect support against live [pricing](https://bitly.com/pages/pricing); legacy/custom accounts can differ, and remaining allowance is a separate question. |
| QR association context | The QR-detail read for associated QR info — resolve internally and show title, never ID. No QR mutation is needed for metadata cleanup. |
| Update existing link | The link-update action (by link ID): optional `title`, `tags`, `long_url`, `archived`, `dynamic_routing`. Send only confirmed changed fields. |
| Bulk-update existing links | The group-scoped bulk-update action: one `action` per call — `archive` (boolean target state) or tag edit (`add_tags`/`remove_tags` arrays) — applied to up to 100 link IDs at a time. Returns which IDs were actually updated; treat any omitted ID as unresolved, not applied. Has no title/destination field, so a row needing those still goes through the single-link action. |

Field behavior: `title` is the descriptive name, not the path — an empty value is documented to leave it unchanged, so clearing isn't established as supported. `tags` on the single-link action replaces the whole list (`[]` clears it; omitting preserves it); the bulk action instead adds/removes only the named tags, leaving the rest untouched. `archived: true` hides a link from most views but it still redirects; `false` restores visibility — both actions support this. `long_url` changes the destination and can affect coupled QR visitors; existing dynamic-routing rules can still override it regardless. `dynamic_routing` replaces all rules when sent, `[]` clears them — omit during ordinary cleanup.

Prefer the bulk-update action whenever a row's confirmed changes are archive and/or tags only — it's one call per batch of up to 100 links (even for one link) instead of looping the single-link action, and its tag add/remove avoids the single-link path's full-list-replace overwrite risk. Neither action has a group argument, revision precondition, idempotency key, or (for the single-link action) transactional multi-link support — establish group/ownership before writing, re-read/re-verify before and after, and disclose/reconcile any unexpected untouched-field change rather than broad-overwriting it.

Avoid bulk-*upload* tooling for ordinary cleanup — distinct from the bulk-*update* action above: upload can create new assets, trigger async processing, and send a completion email. Only use an explicit, separately confirmed bulk-file workflow — never as a preview or entitlement test.
