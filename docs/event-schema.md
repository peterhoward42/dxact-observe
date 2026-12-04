# Event schema

## Consumer role and frozen first slice

**dxact-draw owns the emit contract.** This document describes the envelope
Observe validates and the wider event design we may grow into. The Phase 1
frozen slice (`Application opened` with `plain` / `deep_link` arrival) is
defined in
[consumed-event-contract.md](./consumed-event-contract.md) and authored in
`dxact-draw/docs/observe-event-contract.md`. Query semantics and the shared
fixture corpus are in [first-queries.md](./first-queries.md).

## Broader design direction

- The events currently emitted from dxact-draw provide a conceptual incumbent 
  event schema that points us in roughly the right direction.
- But this should probably changed according to the following pressures:
	- They have been unduly influenced by Vercel's needs and API
	- Vercel Analytics is oriented toward conventional websites and page
	  visits. DrawExact is effectively a single-page application; most
	  meaningful interactions happen inside the app rather than through
	  navigation between pages, so that model is not necessarily a good fit.
	- Pete finds their names and parameters frankly difficult to understand
	  (despite guiding their formation). They should be much easier to grasp.
	- I think we might need some kind of schema versioning to cope with changes
	  down the line - not sure - needs some analysis

## Design around questions

- Design telemetry around the questions we might eventually want to answer,
  then identify the data required to answer them.
- Prefer a small set of clear, self-explanatory generic event types with
  qualifying parameters, rather than a separate event type for every concrete
  action. For example: one "command executed" event with the command name as a
  parameter, rather than one event type per command.
- Illustrative types only (not an agreed catalogue): application opened;
  command executed (which command); help opened (which resource); video viewed
  (which video; short or long).
- The product questions are in [product-questions.md](./product-questions.md).
  The draft event names and parameters are in
  [event-catalogue.md](./event-catalogue.md). They are not final until we say
  we are willing to implement that list. Only the Phase 1 slice is frozen for
  implementation; see consumed-event-contract.md.

## Common event envelope

One JSON object per POST body (`Content-Type: application/json`). After
validation, storage writes a compact single-line re-encoding of the **accepted
envelope** (including `params`), not the raw POST body. Key order does not
matter on ingest; when writing the stored object, put `time` first so a
single-line object is easy to skim.

```json
{"time":"2026-11-24T08:45:12.345Z","type":"Application opened","proxy_user_id":"8e6a4c1d-5f29-4e83-9e10-42bd735af0c2","schema_version":1,"params":{"experience":"editor","arrival":"plain"}}
```

| Field | Meaning and rules |
| --- | --- |
| `time` | When it happened, UTC. RFC 3339 with a `Z` suffix; fractional seconds allowed. Reject missing `Z` or non-UTC offsets. This payload timestamp is authoritative for reconstructing activity. It is not the GCS object's upload or creation time; network delays and retries can make those differ. |
| `type` | What happened. Non-empty string. Catalogue names as written (for example `Application opened`). |
| `proxy_user_id` | Persistent pseudonymous user identifier (see Identifying users). Represented as a UUID in standard `8-4-4-4-12` hex form. Minted by the sender; ingest only checks form. |
| `schema_version` | JSON number so historical records can be recognised (see Schema versioning). Only `1` is accepted for now. |
| `params` | Information particular to that event, as a JSON object (may be `{}`). Individual events can gain fields here without restructuring the envelope. Envelope validation does not inspect keys inside `params`. |

Reject top-level arrays, multiple events in one body, missing envelope keys,
unknown top-level keys, or a `params` value that is not an object.

The fresh UUID used in the GCS object name
(`events-v1/YYYY-MM-DD/<event-uuid>.json`) is a storage/naming concern on the
ingest side. It is not in this envelope, and the emit contract does not supply
it.

Fractional seconds are allowed so actions that fall in the same clock second
can still sort into a plausible order when reconstructing a visit — for
example opening the examples list and immediately choosing an example. That
is not a hard guarantee: two events can still share the same timestamp. If
unambiguous ordering of events with identical timestamps becomes necessary,
a per-user sequence number can be added later.

## Schema versioning

- When the format changes, increment the schema version on new events.
- Do not rewrite historical telemetry objects simply because the schema moved.
- A version-aware loader recognises earlier versions and converts them into the
  current in-memory data model when loading.
- Obsolete fields can be ignored during that construction; historical records
  stay as stored.

# Identifying users with a proxy user ID

DrawExact mints and persists `proxy_user_id` in the browser. Observe checks UUID
form only. Lifecycle rules and the storage key live in
`dxact-draw/docs/observe-event-contract.md`.

- We didn't need a proxy user ID with the Vercel telemetry because it did that
  for us.
- Each event carries a persistent proxy user ID minted by the sender. This is
  not a verified personal identity.
	- A unique string that keys one browser/device environment.
	- Use a UUID (standard `8-4-4-4-12` hex form on the wire).
	- DrawExact reuses the ID on subsequent visits while browser storage remains.
- The proxy user ID identifies one browser installation, not a person across
  devices. That is an accepted compromise; recognising the same person across
  devices would need more infrastructure and potentially account identity.
