# Consumed event contract

This service receives telemetry from DrawExact and analyses it in the Svelte
application. **dxact-draw owns the emit contract.** This document records what
Observe expects to ingest and validate so later phases stay aligned with the
emitter. When the contract changes, update dxact-draw first, then mirror the
change here.

The authoritative emitter documentation is
`dxact-draw/docs/observe-event-contract.md`.

## Common envelope

Each POST body is one JSON object. Observe’s envelope validator
(`internal/event`) accepts:

| Field | Rules |
| --- | --- |
| `time` | UTC RFC 3339 with `Z` suffix; fractional seconds allowed. |
| `type` | Non-empty string. |
| `proxy_user_id` | UUID in standard 8-4-4-4-12 hex form. |
| `schema_version` | JSON number. Only `1` is accepted today. |
| `params` | JSON object (may be `{}` at the envelope layer). For ingest, `internal/event.ValidateIngest` checks Phase 1 event types and their params after the common envelope passes. |

## First slice: Application opened

This is the only event type required for the first three Observe queries. One
emitted event is one visit.

| Param | Allowed values | Meaning for analysis |
| --- | --- | --- |
| `arrival` | `plain`, `deep_link` | Whether the visit started on the plain address or a deep link. |
| `experience` | `viewer`, `editor` | Mobile Viewer versus desktop. Not used by the first three queries but carried on the wire for later product questions. |

DrawExact sends this event once per application load. The payload `time` sets
visit time. `proxy_user_id` groups events into one browser installation.

Deeper catalogue material in [event-catalogue.md](./event-catalogue.md) remains
design for later emission work. It is not a second owner of the wire format.

## Shared fixtures

The Phase 1 fixture corpus lives under `testdata/phase1-fixtures/`. It is the
single source of example events for storage, API, analysis, and UI tests in this
repository. Expected answers for the first queries are documented in
[first-queries.md](./first-queries.md).

## Public event read API

The Svelte application loads stored events with `GET /api/events` on the same
origin as the UI. The response is a JSON array of validated envelopes in
ascending event-time order. The route performs no analysis; it only lists and
reads through the storage boundary.