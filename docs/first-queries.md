# First Observe queries

These are the first three questions the Svelte analysis application will answer.
They use only `Application opened` events from the Phase 1 contract. The emit
rules are in dxact-draw; the semantics here are what Observe implements when
reading stored envelopes.

## Definitions

One `Application opened` event is **one visit**. Visits are not split by
inactivity in this slice.

One distinct `proxy_user_id` is **one unique user** (one browser installation).
The same person on two devices counts as two users.

Event **calendar days** use the UTC date of the payload `time` field, not upload
time or the viewer’s local timezone.

For query 1, **the last seven days** means the seven UTC calendar dates ending
on a chosen reference “today”. Tests use the reference date documented with the
fixture corpus so answers stay deterministic.

For query 3, the **arrival proportion** uses every `Application opened` event in
the dataset as the denominator. It measures visit arrivals (plain versus
deep_link), not unique users assigned to one route.

## The three queries

1. How many visits and unique users were there on each of the last seven UTC
   days?
2. How many unique users have there been to date?
3. What proportion of visits arrived through a plain URL rather than a deep
   link, to date?

## Fixture corpus and expected answers

The shared events are in `testdata/phase1-fixtures/events.json`. They are ordered
by `time` within the file so later phases can test stable sorting and grouping
by `proxy_user_id`.

**Reference today for tests:** `2026-12-03` (UTC).

### Query 1 — daily visits and unique users (2026-11-27 through 2026-12-03)

| UTC date | Visits | Unique users |
| --- | --- | --- |
| 2026-11-27 | 2 | 2 |
| 2026-11-28 | 1 | 1 |
| 2026-11-29 | 1 | 1 |
| 2026-11-30 | 1 | 1 |
| 2026-12-01 | 2 | 2 |
| 2026-12-02 | 1 | 1 |
| 2026-12-03 | 2 | 2 |

The corpus includes one older visit on `2026-11-26` so tests can show that day
falls outside the seven-day window.

### Query 2 — unique users to date

**5** distinct `proxy_user_id` values appear in the corpus.

### Query 3 — plain arrival proportion

**7** of **11** visits have `arrival` = `plain`, so the plain proportion is
**7/11** (deep_link count **4**).