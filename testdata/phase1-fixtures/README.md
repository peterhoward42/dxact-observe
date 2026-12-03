# Phase 1 fixture corpus

This JSON array is the shared conceptual fixture corpus for PCH adoption work in
`dxact-observe`. Later phases use the same events for storage reads, the public
event API, the in-memory analysis model, query implementations, and UI tests.

Each object is a complete envelope accepted by `internal/event.Parse`. Query
semantics and the expected answers are in
[docs/first-queries.md](../../docs/first-queries.md).

Events are listed in ascending `time` order. Two events on `2026-12-01` share
the same whole-second timestamp but differ in fractional seconds so ordering tests
can distinguish them. Several `proxy_user_id` values repeat across days so
grouping and unique-user counts are non-trivial.