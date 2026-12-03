# Links and Codes Planning output formats

Default presentation; explicit customer scope/format/length requests take precedence. Keep enough detail to review changes or findings, without forcing unrelated sections.

Include a concise entitlement note beneath the proposal: organization plan, features verified/unverified, allowance uncertainty, and a link to the [pricing page](https://bitly.com/pages/pricing) with checked date. Distinguish published allowances from remaining account allowance and account-specific exceptions; if the page couldn't be read, say so rather than claiming a successful check.

Always include one Title column, Tags, and one full short-link column (domain + back-half combined, no separate columns) in previews and results. The row Title covers the link and its QR by default — only split them if the customer requests distinct titles, explained beneath the table. Adapt other columns to the request but keep what's needed to review destinations and spot partial success; use real data in completed results (bracketed tokens below are field placeholders, not facts).

Titles distinguish campaign/content and channel/placement; tags reuse relevant account vocabulary to group assets, staying optional and separate from UTM attribution. For a row with an unresolved sensitive-looking destination, show `Destination needs review` instead of the URL or value, explain the field/category needing replacement, and don't treat that row as ready for creation.

## Before creation

Campaign: [name if relevant] · Workspace: [verified workspace] · Domain: [chosen domain and why]

| Channel / placement | Final destination including tracking | Title | Tags | Proposed short link |
| --- | --- | --- | --- | --- |
| [channel] | [complete destination] | [title] | [suggested existing or new optional tags; may be empty] | [proposed full URL; not created, or pending creation] |

Use the customer's chosen available domain, else the verified group preference, else disclose `bit.ly`; surface configured custom-domain alternatives when relevant. Keep source/channel names out of back-halves; use destination UTMs for attribution only once tracking eligibility is verified or the customer opts into manual UTMs — if unavailable/unverified, show the supplied destination and explain why, preserving existing UTMs. When custom back-halves are supported, every proposed short link gets a campaign-based custom name with a neutral unique suffix (history informs style, not whether to offer customization); fall back to automatic codes only for an explicit preference or a disclosed limitation — after checking configured domains, candidate usage and existing tags first. Report candidate-check results next to the table, distinguishing "not found in checked links" from verified availability, and distinguish plan support from per-keyword availability — never infer either from a creation call simply accepting a `keyword`. Label unverifiable support/availability as unverified; never create a link just to test availability in preview mode. Leave automatic back-halves pending rather than inventing a code — proposed URLs are review values, not created links or assigned IDs.

Apply the naming defaults from SKILL.md, preserving explicit customer conventions and existing/generated URL casing. Briefly explain naming and tracking choices alongside the observed prior-pattern evidence and its scope. Add a QR styling note beneath the preview (proposed colors/patterns/corners/logo where supported, the evidence behind it, and any missing assets or unverified capabilities), and include that styling in the confirmation. Show QR need/access in a column or note — the row Title identifies the QR too. Surface unresolved conflicts next to affected rows. Always get confirmation of the displayed proposal before creating/updating assets; a revised proposal needs its own confirmation, but an already-confirmed exact proposal doesn't need re-asking. Preview-only requests stay read-only.

## After creation

| Channel / placement | Final destination | Title | Tags | Short link | QR access | Status |
| --- | --- | --- | --- | --- | --- | --- |
| [channel] | [verified destination] | [verified title] | [verified tags; may be empty] | [returned short URL, or unavailable] | [returned details/download access, not requested, or unavailable] | [created / link created; QR failed / failed / outcome uncertain] |

Use the actual returned short URL (domain + custom/generated back-half), not a constructed guess. For failed/uncertain rows with no verified link, mark the short link unavailable rather than showing a proposed URL as created.

Keep QR IDs internal — use titles in results, clarification and failure messages. End with a count of completed vs. incomplete rows and the next action needed; don't invent an access URL or image attachment.
