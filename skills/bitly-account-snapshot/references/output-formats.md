# Snapshot output

Use this as the default presentation; explicit customer scope, format and length requests take precedence. Keep enough detail to assess findings without forcing unrelated sections.

Use a concise, business-ready overview with verified organization/group scope, snapshot date/time and stated timezone. No analytics, top-link table, graph or feedback form belongs in the default output.

| Account detail | Current value |
| --- | --- |
| User name / username | Signed-in display name and actual login |
| User account created | User creation date, in stated timezone |
| Organization / created | Verified organization name and its creation date |
| Plan / your role | Reported tier and actual access |
| Selected group / created | Verified name and group creation date |
| Default group | Distinct from selected group |
| Preferred short domain | Actual preference / not set / unavailable |
| Remaining allowance / reset date | Supported value or unavailable |

Don't collapse user, organization and group creation dates into one ambiguous account date. Missing fields stay unavailable; keep emails/internal IDs out unless requested or needed to disambiguate.

| Asset | Retained total | Non-archived | Archived | Latest retained creation |
| --- | --- | --- | --- | --- |
| Links | Underlying links when established | Verified count | Verified count | Actual creation date |
| QR codes | Unique QR IDs | Verified count | Verified count | Actual creation date |
| Pages | Unique Page IDs | Not applicable | Not applicable | Actual creation date |

Add a short note with additional custom back-half URLs and total listed short URLs, explaining the former are extra URLs on existing links, not every customized back-half. If underlying relationships are incomplete, label the count "listed short URLs" rather than claiming a base-link total. Don't describe non-archived links/codes as necessarily live or reachable.

| Page state | Count |
| --- | --- |
| Published, currently verified | Supported count / unavailable |
| Unpublished drafts, verified | Supported count / unavailable |
| Publication state unknown | Count unresolved |
| Pages with unpublished edits | Supported count / unavailable; may overlap published Pages |

Publication counts must be mutually exclusive and reconcile with the retained total; unpublished edits is separate and can overlap, so don't add it into the publication buckets. State unresolved contradictory metadata. Latest dates refer to retained assets, not deleted ones; missing timestamps limit completeness.

State that counts include retained assets across available history — deleted assets and past group transfers aren't part of any verified lifetime total. Note incomplete pagination or inaccessible-group limits beside each affected count, and don't treat sampled counts as exact or use them to calculate remaining monthly capacity.

| Domain | Setup | Group access |
| --- | --- | --- |
| Actual domain | Bitly confirmed setup; enabled / pending / reported error / unavailable | This group can use it / unavailable |

Include the domain-default check: not set / verified and usable / reported issue / verification unavailable. A preferred domain is confirmed usable only after checking its setup and group association.

For large organizations, summarize accessible-group count plus clearly bounded group/default rows; note that uninspected preferences aren't checked. Include only useful, evidence-grounded observations, and end with read-only status and any material limitations.
