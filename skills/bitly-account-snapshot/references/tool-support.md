# Snapshot tool support

Behavior inspected October 7, 2026 against current Bitly read capabilities. Discover current schemas before execution and request JSON when supported; availability doesn't establish permissions or completeness.

| Purpose | What it exposes and constraints |
| --- | --- |
| Signed-in context | The user-identity read exposes login, name, default group, activity and profile/security metadata. Don't output email unnecessarily; identity isn't an organization plan. |
| Organization plan | The organization-list read exposes name/GUID, tier, role, activity and associated domains. Select by verified group association, not group name or default-user assumption. |
| Accessible groups | The group-list read (optionally filtered by organization) returns accessible groups across organizations unless filtered; no cursor argument exists, so inspect returned coverage rather than claiming full membership. |
| Selected group | The group-detail read exposes organization association, role, active state and `bsds`; verify explicit selection against current data. |
| Preferred domain | The group-preferences read exposes `domain_preference`. Empty means no explicit preference reported, not that no domain is attached; no general title/tag/UTM default fields are exposed. |
| Member domain view | The cross-organization member domain list shows only verified, usable domains with no setup state — don't use it alone for a selected organization's inventory or to detect pending/error domains. |
| Organization domain setup | The organization-scoped domain-setup read (admin permission required) returns verification state and settings, including pending domains. Pass the selected organization explicitly; omit only for an intentionally admin-wide view. |
| Domain follow-up | The per-domain detail read exposes verification and, when available, HTTPS/HSTS, redirect and certificate data; requires group access or org admin role. |
| Asset counts | The group link-listing read (archived both/size 100/cursor), group QR-listing read (same options) and group Page-listing read (size 100/cursor). Omit query/tag/date filters for inventory, follow cursors even when a page returns fewer rows than requested, and deduplicate link IDs, QR IDs and Page GUIDs separately. |
| Custom back-half relationship | A link response can include a base object's aliases as separate entries. Compare exact normalized domain/path IDs; report underlying links in the main table and extra back-half URLs in a note only once relationships are fully resolved — shared destination doesn't establish alias identity. |
| Inventory limits | Archived links/QR codes stay included; deleted assets and historical group transfers aren't reconstructed. Pages have no archived filter and an ambiguous publication status; no lifetime-creation aggregate exists. |
| Creation dates | User/org/group creation fields are distinct in scope. Links use `created_at`; QR codes and Pages use `created`. Compute newest retained creation per asset type after full pagination — modification/publication dates aren't substitutes. |
| Page publication check | Use a single-Page detail read only for genuinely uncertain list-level states. A historical last-published timestamp doesn't prove current live status, and an edited flag only means pending changes exist; contradictory or undocumented state stays unknown. No publication mutation is needed. |
| Analytics boundary | Don't call ranking or analytics endpoints during a snapshot; handle explicitly requested performance as a separate response. |
| Published features | Use current https://bitly.com/pages/pricing for plan feature/limit questions — it supports generic comparisons, not remaining quota or negotiated Enterprise terms. |
| Allowance / billing | No quota, allowance, renewal, reset-date or subscription read currently exists. Re-discover if needed; don't invent one or calculate capacity from historical lists. |

Read-only development evidence, October 7, 2026: user display name/login/creation date, org/group creation metadata, and domain setup/preferences were all exposed. One group's complete pagination returned 274 unique short URLs (93 aliases, 181 underlying links), 11 QR codes and 11 Pages, five short URLs archived; a 99-row first page still carried a cursor, so counting only it would have understated inventory. These are retained-inventory counts, not verified lifetime creations. No account settings or assets were changed.
