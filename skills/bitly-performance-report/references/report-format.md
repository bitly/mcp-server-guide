# Performance report format

Default presentation; explicit customer scope/format/length requests take precedence. Keep enough detail to review findings without forcing unrelated sections.

Use this hierarchy for any report-routed request, including casual performance questions — not for simple lookups or bounded tool answers. Scale depth to requested scope, not prompt formality: an explicit single-metric report gets a concise brief with relevant sections, not a full account report. Bracketed fields are template slots; omit irrelevant rows instead of fabricating values.

# [Scope] performance — [period]

Workspace: [verified group name] · Selection: [whole group / rule / selected short links and QR titles]

Identify QR codes by title; keep internal QR IDs out of customer-facing output.

Current window: [local start–end, coverage] · Comparison: [local start–end or not requested/unavailable]

Reporting time zone: [explicit user choice or trusted current user zone, preferably IANA] · Snapshot: [local timestamp with offset]. If aggregation uses a different zone, call it out separately next to affected totals/graphs — a UTC aggregate isn't a local-day total just because its label was converted.

## Executive summary

[Lead with the most consequential finding and its decision implication, then two or three more material findings with counts/changes. Keep conclusion-changing qualifications beside the finding. No conversational openings, unsupported causes, or invented performance scores.]

## Top-level metrics

| Metric | Current period | Comparison period | Change |
| --- | --- | --- | --- |
| Link clicks | [verified total or unavailable] | [verified total or unavailable] | [absolute and % when meaningful] |
| QR scans | [verified total and coverage or unavailable] | [verified total and coverage or unavailable] | [supported change] |

Include a performance-over-time graph by default when rendering and time-series data allow: daily clicks for monthly/month-to-date reports, QR scans in a separate plot. Comparisons show both periods aligned by date or day-of-period, with incomplete days and snapshot time marked and missing/future/unmatched dates left empty. Keep totals in the table regardless. Omit the graph only for an explicit text-only request or unavailable rendering/data, stating which.

## Key insights

Prioritized insights go before supporting breakdowns. Connect geography, channels, devices, time patterns and link contributions where evidence permits. Each finding needs its counts/change, business implication, and material limitation. Distinguish fact from hypothesis; surface small bases and unequal exposure where they change interpretation. For joint/cohort claims, name the source and selection rule — independent facets can't establish their intersection.

## Recommended actions

A short ordered list tied to the strongest findings: the action, why it matters, what to review/measure next. No invented owners, deadlines, budgets or revenue. Omit speculative actions when evidence is thin.

## Supporting analysis

Comes after summary/metrics/insights/actions. Include only relevant available sections — don't pad with irrelevant or unavailable data. Keep comparison order and metric labels consistent throughout.

### Top links

| Rank | Title / short link | Clicks in reported window | Relevant observation |
| --- | --- | --- | --- |
| [rank] | [verified title and link] | [count] | [supported observation] |

Label ranking scope, size and incomplete retrieval. A limited group-wide top list isn't a campaign-wide ranking.

### Geography

Country/city comparisons where available: readable country names, cities qualified by country/region to avoid merging places. Show leaders and material movers with absolute/percentage change and shares; include QR geography separately from clicks. State row limits, residual/unknown buckets and missing city detail near the table.

| Country or city | Prior [metric] | Current [metric] | Change | Observation |
| --- | --- | --- | --- | --- |
| [Verified segment] | [count] | [count] | [absolute/%] | [share/movement] |

### Devices and traffic sources

Separate comparison tables for device form factor, OS, and referrers/networks where available, plus QR browser/OS detail for supported QR scopes. Label the metric in every table (e.g. engagements, not clicks, for group devices/referrers); retain direct/other/unknown categories; use the matching total as share denominator — never compare engagement facets to click totals as the same metric.

### Available AI traffic

[Supported metric and agent breakdown if available.] Scope: [group or selected links]. Window: [fixed 90-day group window or verified per-link window; unknown if unresolved]. May cover a different window than the main report — never show it as a percent of link clicks.

## Methodology and data limitations

State data source (Bitly analytics), scope/selection, reporting timezone, retrieval snapshot and relevant metric definitions. List missing/failed data and its impact, with material qualifications also repeated beside affected findings. Never infer conversions or sales. If no analytics is available, give an explicit unavailable brief stating the access needed.
