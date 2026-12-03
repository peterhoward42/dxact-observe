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

The first three example queries are:

1. How many visits and unique users were there on each of the last seven days?
2. How many unique users have there been to date?
3. What proportion of visitors arrived through a plain URL rather than a deep
   link, to date?

Fixtures should exercise loading, modelling, querying, and display without
depending on live traffic.

## Google Cloud project

Pete has created a new Google Cloud project named `drawexact-observe` under his
`peterhoward42` account. The `dxact-observe` repository is connected through
Developer Connect, and repository pushes are the authoritative build and
deployment path.

The configured service is `observe-svc` in `europe-west1`. It allows public
access, accepts direct internet ingress, and scales down to zero instances. Its
current endpoint is
`https://dxact-observe-git-393303007482.europe-west1.run.app`.

The connected build currently fails. Repairing it can wait until the cloud
implementation phase, when the build must be made to run the repository's full
frontend and Go build path. Secrets must not be copied into the repositories or
planning documents.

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
