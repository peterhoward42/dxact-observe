# Phase 1 fixture corpus

Shared example events for storage, API, analysis, and UI tests in this
repository. Each object is a complete envelope accepted by `internal/event.Parse`.

Query implementations and automated expectations live in `ui/src/lib/queries.js`
and the matching tests. Events are listed in ascending `time` order. Two events
on `2026-12-01` share the same whole-second timestamp but differ in fractional
seconds so ordering tests can distinguish them. Several `proxy_user_id` values
repeat across days so grouping and unique-user counts are non-trivial.

**Reference today for tests:** `2026-12-03` (UTC).

Expected answers for the three Phase 1 queries against this corpus:

1. Daily visits and unique users for `2026-11-27` through `2026-12-03`:
   2/2, 1/1, 1/1, 1/1, 2/2, 1/1, 2/2. An older visit on `2026-11-26` falls
   outside that seven-day window.
2. Unique users to date: **5**.
3. Plain arrival proportion: **7** of **11** visits (`arrival` = `plain`).
