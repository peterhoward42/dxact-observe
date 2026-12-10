# drawexact-observe

Observability service for DrawExact. One Go HTTP service on Cloud Run receives
telemetry events, stores them in GCS, and serves a small Svelte app that answers
a few usage questions from those events.

Emit ownership lives in **dxact-draw**
(`dxact-draw/docs/observe-event-contract.md`). This repo validates and stores
what DrawExact sends, and analyses the Phase 1 slice it already emits.

## What lives where

- Day-to-day build, test, run, and smoke: this README and the Makefile.
- Cloud project, URLs, bucket, and CORS:
  [docs/google-cloud-platform.md](docs/google-cloud-platform.md).
- Public endpoints and hardening gaps:
  [docs/access-control.md](docs/access-control.md).
- Product questions we still want to answer:
  [docs/product-questions.md](docs/product-questions.md).
- Events and fields for that future set:
  [docs/event-catalogue.md](docs/event-catalogue.md).

How the service works today is in the code and the Makefile. Prefer those over
adding more prose.

## Go and Svelte in one repo

This is one deployable service with two source trees.

Go owns the HTTP service: ingest, storage, CORS, and serving the built UI. The
Functions Framework entry point is at the repo root (`function.go`). Application
logic lives under `internal/`. The same binary is what Cloud Run runs.

Svelte owns the analysis UI. Its source and Vite tooling live under `ui/`. The
browser runs that app; Go does not implement the queries. The UI talks to the
backend on the same origin (for example `GET /api/events`).

Make joins the two before any full Go build of the root package. It builds the
Svelte app, then copies `ui/dist/` into `static/` at the repo root. `static/` is
generated and gitignored. The root Go package embeds that tree with
`//go:embed static` and passes it into the app as an `fs.FS`, so the compiled
binary carries the UI with it. Everyday `make test` only exercises
`./internal/...` and does not need a staged `static/` tree. `make verify`,
`make run`, and Cloud Build all stage first via `make stage-ui-assets`.

## Prerequisites

- Go (module version in `go.mod`)
- Node.js major version from `ui/.nvmrc` (22), ideally via nvm
- Python 3 for the smoke scripts
- A unix-like shell (Make uses bash)

You do not need Google Cloud credentials for everyday local work. Local
`make run` uses in-memory storage unless you set `OBSERVE_EVENTS_BUCKET`.

## Everyday development

From the repo root:

1. **Quick Go tests** (no frontend build): `make test`
2. **Full check** (stage the UI, UI tests, whole-module Go tests and build):
   `make verify`
3. **Run locally** (stages the UI, serves on `127.0.0.1:8080` by default):
   `make run`

Optional: `make golines` rewrites Go sources to an 80-character line length.
It is not part of `test` or `verify`.

For UI-only work you can use normal Vite/Svelte tooling under `ui/`. Anything
that must match the embedded binary still goes through Make, as above.

## Smoke checks

Against a service that is already up:

```text
make smoke-preflight BASE_URL=https://dxact-observe-git-….run.app
```

`smoke-preflight` is GET and OPTIONS only. Use it against production or local
services without writing events.

To stage, boot a local process, and run full smoke (POST ingest and persistence):

```text
make smoke-local
```

For a local process with preflight only (Phase 5 gate):

```text
make smoke-preflight-local
```

`make cloud-build-check` validates the repo’s Cloud Build config without
submitting a build.

## Deploy

Push to `main`. Developer Connect starts Cloud Build from `cloudbuild.yaml`,
which stages the UI and deploys Cloud Run service `dxact-observe-git`. Details
are in [docs/google-cloud-platform.md](docs/google-cloud-platform.md).

There is no separate “upload from laptop” deploy path in normal use.
