# Reporting tools and metric semantics

Based on connected Bitly tool definitions as exposed when this skill was written — exposed interfaces, not validated live behavior. Discover current host-prefixed actions/schemas before calling; use structured JSON where supported.

## Resolve scope

Use the user-identity, group-list and group-detail reads for account/group context. The group link-listing read exposes `query`, `tag`, `archived`, `size` (string; max 100) and `search_after`; multiple `tag` values AND, so query separately and merge unique IDs for OR. Follow pagination for the selected scope. Creation-date filters use Unix seconds as strings and don't filter analytics event dates.

Use the link-detail read for metadata and internal QR IDs; use the group QR-listing and QR-detail reads to resolve QR entities. Identify QR codes to customers by title, never ID; disambiguate duplicate titles with destination/context. Don't assume complete campaign QR association without verifying responses — an explicit link list can support click totals even when scan coverage is unresolved. Count each resolved QR code once across paginated/repeated lookups, and report only established scan coverage, never treating unresolved associations as zero.

## Select supported analytics

| Scope | Supported reporting use and constraints |
| --- | --- |
| Group analytics read | Required `group_guid`, `dataset`, `dimension`. Clicks: cities, countries, device_os, over_time, referrers, top. Scans: cities, countries, over_time, top. Engagements: cities, countries, devices, over_time, referrers, referring_networks, top. Agentic traffic: summary only. |
| Group link-ranking read | Required `group_guid`, `sort: "clicks"`; optional `size` (number), time fields. Rankings are group-scoped and size-limited — don't use as campaign rankings without verifying coverage. |
| Per-link analytics read | Required `bitlink_id`, `dimension`. Clicks: summary/over_time. Engagements: engagements_summary/engagements. Agent breakdown: agentic_traffic. Facets: countries, cities, devices, referrers, referring_domains. |
| Per-QR analytics read | Required `qrcode_id`, `dimension`. Scan summary/over_time; countries, cities, device_os, browsers. |

Group clicks/scans/engagements have no `summary` dimension — sum `over_time` counts for the window after validating buckets/completeness. Group `agentic_traffic` is the exception: use `summary`, label fixed 90-day coverage, and note it ignores `unit`/`units`/`unit_reference`.

Interpret datasets, don't rename by field name: group QR/engagement responses may call their count field `clicks`; group clicks/referrers is documented to return engagement counts, not pure clicks; group engagements include clicks+scans+button clicks; link AI traffic is separate from clicks, not a subset. Verify semantics before producing ratios or combined totals.

## Date arguments and comparison

Analytics expose `unit` (minute/hour/day/week/month), `units` (string count, default 30), `unit_reference` (ISO end timestamp). Avoid defaults when a specific period is requested. Boundary inclusivity, bucket timezone, retention and per-dimension support aren't conclusively documented — verify returned buckets and known-event boundaries before claiming exact calendar alignment; don't infer semantics from parameter names alone.

Timezone: default to the user's trusted current IANA zone unless they pick another; resolve local boundaries with that zone's DST rules. The [official metrics guide](https://dev.bitly.com/docs/tutorials/retrieve-metrics/) documents an ISO-8601 `unit_reference` with offset, but that doesn't establish every endpoint buckets in that zone — check live schemas, don't invent a `timezone` field, and inspect returned timestamps/coverage/boundaries. UTC daily aggregates can't become exact local totals by relabeling; regroup finer buckets into local days only when they fully cover the interval, otherwise show actual UTC coverage alongside the requested zone and withhold exact local comparisons — don't assert the boundary difference is immaterial.

Use identical metric definitions and compatible granularity across both periods; sum only non-overlapping relevant entities/buckets. Absolute change = current − prior; percent change = `(current − prior) / prior * 100` when prior is positive and both periods are valid. Zero prior → percent undefined; unavailable prior → comparison unavailable.

Group analytics has no tag/campaign filter — resolve entity selection first for campaign reporting. Full response schemas, complete QR coverage, ranking pagination, link-level AI retention window, timezone guarantees and entitlement behavior aren't fully established; label limitations rather than extrapolate. No schema exposes skill/version/run-ID attribution — don't invent arguments. Scope stays clicks/scans/available AI traffic, not sales attribution or link allowance.

## Facets, coverage and combined insights

Default full-report facets: group clicks/countries+cities+device_os; engagements/devices and referrers-or-referring_networks; QR scans/countries+cities. Selected links expose countries/cities/devices/referrers/referring_domains; selected QRs expose countries/cities/device_os/browsers. Don't assume group facet semantics transfer to per-link/QR scope.

Request enough rows for meaningful leaders/movers in both periods, following pagination or larger size where accepted. A segment absent from a limited top list is unavailable, not zero — compare only the union of verified values. Match cities by country/region/subregion as well as name; retain unknown categories and keep direct/missing referrers distinct from attributable channels (a destination UTM is a link label, not referrer evidence).

Observed responses have shown facet rows labeled `clicks` even for engagement/scan datasets, with cities also returning `other_metrics`; `summary.total_value` reflects returned rows, not the whole-group total (example: top-100 cities plus the other-city bucket summed short of the verified group total, and countries had a similar uncovered remainder). Reconcile returned rows and residual buckets against the independently verified total; label gaps as unclassified/unreturned coverage without assuming cause, and never use returned-row totals as whole-group share denominators. Empty QR city rows with scans in `other_city_clicks` mean missing city detail, not zero scans.

Exposed analytics arguments give one dimension, scope ID, dates and size — no cross-filter or joint dimension. Independent facets support only parallel-trend statements, not channel-by-country counts (a shared multi-channel link can't be isolated by one referrer row). Where a joint claim is needed, resolve a verified channel-specific link cohort via metadata/tags/UTMs and aggregate its geography across both periods, deduplicated and labeled for completeness; otherwise say the intersection is unavailable and suggest a tracked-link cohort or a source with joint event data.

Where coverage supports it, compute segment absolute/percent change, daily rates when periods differ, share of the matching total, and share-point change — zero prior is new observed activity, missing is unavailable. Prioritize material absolute movement, contribution to overall change, and concentration/mix shifts; show small bases alongside large percentages. Creation dates/partial exposure can explain comparability limits but not traffic causes; treat automation, channel effectiveness and audience intent as hypotheses unless directly supported.
