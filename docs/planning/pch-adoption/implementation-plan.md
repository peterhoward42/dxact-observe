# PCH adoption implementation plan

## Goal

Deliver the first useful DrawExact observability system across `dxact-observe`,
`dxact-draw`, and `dxact-wasm`. DrawExact will send a deliberately chosen first
event slice to the deployed service, and the Svelte application will load those
events, build its own analysis model, and answer three initial queries.

The existing Phase 2 local-ingest implementation is the starting point. This
plan supersedes the old sequence for the work it covers.

## First queries and settled decisions

1. How many visits and unique users were there on each of the last seven days?
2. How many unique users have there been to date?
3. What proportion of visitors arrived through a plain URL rather than a deep
   link, to date?

These are deliberately simple first examples rather than a commitment to the
event catalogue's full `Now` slice. They require only `Application opened`,
with the common envelope and an arrival parameter distinguishing `plain` from
`deep_link`.

For these queries, one `Application opened` event is one visit, and one
`proxy_user_id` is one unique user. Daily results use the event's UTC date and
include the seven UTC calendar dates ending today. The arrival proportion uses
all `Application opened` events as its denominator, so it measures visit
arrivals rather than attempting to assign a user who may use both routes to one
route.

Pete has created the Google Cloud project whose display name is
`drawexact-observe` and whose project ID is `drawexact-observe-516616`. The
project contains the Cloud Run service `dxact-observe-git` in `europe-west1`;
`observe-svc` is not present. The service allows public access. Its verified
production URLs are
`https://dxact-observe-git-jmn77r24dq-ew.a.run.app` and
`https://dxact-observe-git-393303007482.europe-west1.run.app`. DrawExact should
POST ingest to that origin's `/` path. The same-origin Svelte UI and
`GET /api/events` live there too.

Developer Connect feeds a Cloud Build trigger in `europe-west2`, which watches
the GitHub `main` branch and deploys to that Cloud Run service. The
`dxact-observe` work now happens directly on local `main`, while pushes remain
manual deployment actions. Both earlier failed builds fetched the old
documentation-only remote `main` revision, before the application commits had
been moved onto local `main`. The buildpack therefore found no Go files or
`go.mod`; this failure says nothing about the current Go application.

The repository now owns that build path: `cloudbuild.yaml` runs
`make stage-ui-assets`, then the Go buildpack with Functions Framework target
`Observe` from `project.toml`, then updates `dxact-observe-git` and sets
`OBSERVE_EVENTS_BUCKET=drawexact-telemetry-events`. The registration in
`function.go` remains valid: `init` registers the handler named `Observe`, and
the buildpack target selects it. Production persistence uses the private GCS
bucket `drawexact-telemetry-events` under the `events-v1/` prefix. Build and
runtime share the default Compute Engine service account
`393303007482-compute@developer.gserviceaccount.com`, which has bucket-level
`roles/storage.objectUser`. Credentials and secrets remain outside Git.

Both event ingestion and the event-read API used by Svelte may be public. The
GCS bucket itself remains private and is accessed only through the service.

Compiled default ingest CORS origins are `https://drawexact.click`,
`https://www.drawexact.click`, `https://app.drawexact.click`, and
`http://localhost:5173`. Preview origins can be added through
`OBSERVE_INGEST_ORIGINS` when a preview deployment is used for live
verification.

## Execution model

The implementation will be driven from `dxact-observe`, but phases may change
all three sibling repositories. Every phase starts in a fresh Cursor agent
session. The plan is the source of truth, and the session receives only its
phase number plus an instruction to read this document.

Work in `dxact-observe` happens directly on local `main`, because this
pre-release repository has no consumers that require an integration branch.
Work in `dxact-draw` and `dxact-wasm` remains on their `observe-pch` feature
branches. A local `dxact-observe/main` commit does not authorise a push:
Developer Connect watches remote `main`, so every push is a deployment action
reserved for a manual checkpoint.

Phases run sequentially and fail fast. Each completed phase adds `— DONE` to
its heading only after its exit gate passes. The runner must support starting
and ending at a chosen phase so work can pause at manual checkpoints.

Automated implementation phases do not commit, push, or deploy. Deployment
phases stop at an explicit checkpoint because the existing paired-repository
deployment process can commit and push. The runner must preserve the existing
uncommitted `dxact-wasm/docs/log.txt` change and must not treat it as work
produced by this plan.

## Phases

### 0. Add the fail-fast phase runner — DONE

Add `scripts/run_pch_adoption.py` in `dxact-observe`, based on the standard
multi-session runner. It must preflight `main` in `dxact-observe` and
`observe-pch` in the two sibling repositories, invoke one fresh agent per
selected phase, require the phase's `— DONE` marker, run its exit gate, and keep
logs under a temporary directory.

The runner must tolerate but never modify the known
`dxact-wasm/docs/log.txt` change.

**Exit gate:** the script is executable, its `--help` succeeds, and a preflight
mode verifies the three repositories without starting an implementation agent.

### 1. Freeze the first query and event contract — DONE

Freeze the `Application opened` event and its `plain` / `deep_link` arrival
parameter as the first emitted contract. Record its parameter shape, proxy user
ID lifecycle, and timestamp semantics in `dxact-draw`, which owns the emitted
contract. Update `dxact-observe` documentation to describe itself as a consumer
of that contract rather than a second owner.

Create one shared conceptual fixture corpus in `dxact-observe`. The fixture
events must be rich enough to distinguish correct answers to all three queries,
including ordering and grouping by proxy user ID. Later implementation phases
will use the same fixtures for storage, loading, modelling, queries, and UI
tests.

Review the privacy copy affected by a persistent proxy user ID and include any
required wording change in the product implementation scope.

**Exit gate:** the chosen contract, query semantics, and fixture corpus are
documented; `make test` passes in `dxact-observe`; and `npm test` passes in
`dxact-draw`.

### 2. Add storage reads and the public event API — DONE

Extend the storage boundary in `dxact-observe` so the application can enumerate
and read validated event envelopes without knowing whether they come from
memory or GCS. Keep storage mechanics out of the HTTP layer.

Add a same-origin API route for the Svelte application to load events. It
should return the simple validated event dataset needed by the browser and
contain no query or analysis logic. The route is public and returns
deterministic fixture-backed data in tests.

Keep static-file handling, SPA fallback, ingest, and event reads as distinct
routes with unambiguous method handling.

**Exit gate:** focused storage and application tests cover successful and
failed reads, route separation, and deterministic ordering; `make test` passes
in `dxact-observe`.

### 3. Complete the ingest HTTP contract — DONE

Add CORS handling for POST ingestion from the configured DrawExact origins,
including OPTIONS preflight. Reject unrecognised origins rather than reflecting
arbitrary values. The public Svelte event API remains same-origin and does not
need CORS.

Add a request-size limit and retain strict envelope validation. Validate the
specific event types and parameters selected in Phase 1 at the contract owner
or another single clear boundary; do not create divergent catalogues in the
three repositories.

Remove the temporary accepted-event stdout print before cloud deployment.

**Exit gate:** tests cover allowed and rejected origins, preflight, oversized
bodies, selected event payloads, and the existing status contract; `make test`
and `make verify` pass in `dxact-observe`.

### 4. Build the Svelte analysis vertical slice — DONE

Replace Hello World with a small analysis application. One loader fetches the
event dataset and converts it into a specialised in-memory model grouped by
proxy user ID and ordered by event time. The three query implementations operate
only on that model.

The UI lets Pete choose one of the three queries and displays its result. Tests
must prove that the displayed answers come from the Phase 1 fixtures rather
than hard-coded placeholder output. Loading, request failure, empty data, and
malformed server data must have explicit states.

Add a frontend test command and make it part of full repository verification.

**Exit gate:** frontend model, query, and component tests pass from the shared
fixtures; `make verify` passes in `dxact-observe`.

### 5. Complete the Cloud Run build and add GCS persistence — DONE

Begin by reconciling source and deployment configuration before changing
application behaviour. Confirm that local `main` contains the complete
application revision that Pete will authorise for the Phase 6 push. Replace the
generic buildpack-only path with a repository-owned build that installs and
builds the Svelte application, stages its output for `go:embed`, verifies the
whole Go module, builds the runnable service, and preserves the registered
Functions Framework target `Observe`.

Inspect the project's remaining effective configuration and capture only
non-secret, repository-appropriate values. Confirm the Developer Connect
repository, runtime, build and runtime service accounts, bucket, and
environment-variable names.

Implement GCS storage behind the same boundary as memory storage. Wire memory
storage only for tests and explicit local development; production must use GCS.
Create the bucket and least-privilege runtime access if they do not already
exist.

Keep the integrated build available locally through Make so cloud and local
builds do not implement different pipelines. Do not push merely to test build
discovery; Phase 6 owns the first authorised push and deployment.

Add a repeatable smoke command that can check GET, public event reads,
OPTIONS, valid POST, invalid POST, and persistence against a supplied base URL.

**Exit gate:** GCS behaviour is covered by deterministic tests without cloud
credentials; `make test` and `make verify` pass; the repository-owned cloud
build validates without a push and names the intended connected branch,
service, region, and Functions Framework target; and the smoke command has a
non-mutating preflight mode that succeeds.

### 6. Deploy and verify `dxact-observe` — DONE

Pete reviews the resolved Google Cloud configuration and authorises any final
local commit followed by a push of `dxact-observe/main`. Observe the
authoritative GCP build through deployment, then run the smoke command against
the service URL. Confirm that a posted fixture event can be read back after a
fresh request and appears correctly in the Svelte UI.

Record only non-secret deployment facts needed by subsequent phases, including
the ingest URL and allowed origins. Do not copy credentials into the plan.

**Exit gate:** cloud deployment succeeds and the complete synthetic-event smoke
check passes against the deployed URL.

### 7. Implement the DrawExact event client — DONE

In `dxact-draw`, add one transport for the Phase 1 envelope. It owns proxy user
ID creation and persistence, timestamps, schema version, endpoint
configuration, and delivery. Delivery failures must not break product
behaviour.

Emit `Application opened` once per application load with the correct arrival
parameter. Reuse existing arrival-detection logic only where it means exactly
what the new contract requires. Add tests at the transport and recorder
boundaries.

The old Vercel transport may remain temporarily during live comparison, but
new code must not depend on its event shape.

**Exit gate:** `npm test` and `npm run build` pass in `dxact-draw`, and its
event-client tests produce envelopes accepted by `dxact-observe` contract
fixtures.

### 8. Verify real DrawExact traffic — MANUAL CHECKPOINT

Deploy a live DrawExact preview using the established paired-repository
workflow. Add its exact origin to the deployed ingest configuration, then open
both plain and deep-link URLs.

Verify in the deployed Svelte application that the resulting events persist,
share a stable proxy user ID within one browser, use different proxy user IDs
in different browsers, and change the three query results as expected. Diagnose
discrepancies before removing any old telemetry path.

**Exit gate:** a written smoke record identifies the preview URLs, exercised
flows, received event types, and correct query outcomes.

### 9. Remove superseded telemetry code

Remove the Vercel analytics dependency, injection, transport, obsolete event
catalogues, and code that exists only for the old telemetry path from
`dxact-draw`. Preserve product decision logic only when the replacement uses
it with the same meaning.

Remove the dormant `internal/telemetry` bridge, its app wiring,
`TrackProductEvent` topic, draw-side interpreter, and stale documentation from
`dxact-wasm` and `dxact-draw`. Follow every removal through imports, generated
topics, tests, configuration, privacy copy, and documentation so no
archaeological compatibility layer remains.

Do not alter or delete legacy cloud infrastructure.

**Exit gate:** repository searches find no obsolete Vercel telemetry or
`trackproductevent` path; `make allnative` and `make exportwasm` pass in
`dxact-wasm`; `npm test` and `npm run build` pass in `dxact-draw`; and
`make verify` passes in `dxact-observe`.

### 10. Production deployment and infrastructure handoff — MANUAL CHECKPOINT

Pete authorises the established production deployment workflow for
`dxact-wasm` and `dxact-draw`. Deploy the cleaned replacement, repeat the live
smoke flow, and confirm the three Svelte queries from newly emitted production
events.

After replacement verification, remind Pete to retire the legacy telemetry
infrastructure. That retirement is Pete's responsibility and is not performed
by an agent or by the phase runner.

**Exit gate:** production smoke checks pass, and Pete explicitly acknowledges
the legacy-infrastructure retirement reminder.

## Out of scope

- Queries beyond the first three and events not required to answer them.
- Retiring or modifying legacy telemetry infrastructure.
- Speculative scale work beyond the concrete request-size, origin, and
cloud-quota protections required for this deployment.
- Replacing the established DrawExact deployment workflow.
