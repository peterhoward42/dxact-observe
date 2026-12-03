# PCH adoption working brief

This brief turns the rough notes in `start-here.txt` into the intended first
mission. It is an input to the implementation plan, not yet that plan.

## Mission

Continue from the local ingest work on `phase-2-local-ingest` and produce the
first useful end-to-end observability system for DrawExact. The result should
receive the events that DrawExact actually emits, persist them, load them into
an analysis model in the Svelte application, and present initial query results.

This is one coherent mission across `dxact-observe`, `dxact-draw`, and
`dxact-wasm`. Later improvement and expansion of the analysis are outside this
mission.

## Local application

The local `dxact-observe` application must provide a trustworthy skeleton for
the production system. Tests should show that it accepts and validates the
anticipated DrawExact POST requests, saves valid events through fake storage,
and serves the Svelte application on GET. The HTTP contract must also support
the CORS preflight needed when the DrawExact application posts from a different
origin.

The repository should provide the development tooling needed to build, test,
run, and inspect this complete local path.

## Analysis in Svelte

The analysis pipeline, including the queries, belongs entirely in the Svelte
code. A common loading path should fetch stored event data and turn it into a
specialised in-memory model. Individual queries should operate on that model,
and the UI should let Pete choose a query and see results that are recognisably
derived from the stored data.

The first three queries are:

1. **[Pete to supply example query 1]**
2. **[Pete to supply example query 2]**
3. **[Pete to supply example query 3]**

Fixtures should exercise loading, modelling, querying, and display without
depending on live traffic.

## Existing Google Cloud project

A Google Cloud Function project from an earlier incarnation already exists and
is no longer active. Its configuration is expected to be largely suitable for
this system. Pete will share the relevant configuration so the plan can reuse
the project rather than provisioning an unrelated replacement.

The implementation plan must include a checkpoint for inspecting that
configuration before cloud work is finalised. Secrets must not be copied into
the repositories or planning documents.

## DrawExact integration

`dxact-draw` and `dxact-wasm` must be changed to emit the new event contract in
place of their current telemetry. The real application should then be used to
verify that the deployed service handles its GET, POST, validation, preflight,
storage, and analysis paths correctly.

Once the new path works, telemetry code in those two repositories that has
become redundant should be removed completely, together with code and
configuration that exists only to support it.

## Legacy infrastructure

Retiring infrastructure from the previous telemetry system is Pete's
responsibility and is outside the implementation scope. The plan must contain a
manual checkpoint reminding Pete to perform that retirement after the
replacement has been verified. Automated work must not delete or alter that
legacy infrastructure.

## Completion

The first mission is complete when the deployed system accepts real DrawExact
events, persists them, and presents fixture-backed and live analysis through
the Svelte UI; the old telemetry code has been removed from `dxact-draw` and
`dxact-wasm`; and Pete has reached the checkpoint for retiring the legacy
infrastructure.

## Intended execution

The next planning step is to turn this brief into one master, phased
implementation plan. The phases should be small enough for separate agent
sessions and should have objective exit gates so they can be run sequentially
by a fail-fast script. Manual checkpoints are acceptable for supplying Google
Cloud configuration, authorising or checking deployment, filling in the three
queries, and retiring legacy infrastructure.
