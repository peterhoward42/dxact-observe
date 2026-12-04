# Google Cloud Platform

- Use the Google Cloud project `drawexact-observe` (`drawexact-observe-516616`).
- Deploy one Go HTTP service on Cloud Run that uses the Functions Framework.
  The registered target is `Observe`, set for buildpacks in `project.toml`.
- Developer Connect watches GitHub `main` and starts the Cloud Build trigger
  in `europe-west2`. The trigger reads `cloudbuild.yaml` from the repository.
  The connected repository substitution is `_REPO_NAME=peterhoward42-dxact-observe`.
- That build stages the Svelte application with `make stage-ui-assets`, then
  builds and publishes a container with the Go buildpack, then updates the
  Cloud Run service `dxact-observe-git` in `europe-west1`.
- Verified service URLs:
  `https://dxact-observe-git-jmn77r24dq-ew.a.run.app` and
  `https://dxact-observe-git-393303007482.europe-west1.run.app`. DrawExact
  ingest is `POST /` on that origin. The Svelte UI and `GET /api/events` are
  same-origin on the same host.
- Build and runtime currently share the default Compute Engine service account
  `393303007482-compute@developer.gserviceaccount.com`. The Cloud Build trigger
  also runs as that account.
- Telemetry persistence uses the private GCS bucket
  `drawexact-telemetry-events` in the same project. Objects live under the
  `events-v1/` prefix. The runtime service account has bucket-level
  `roles/storage.objectUser` for create, read, and list of objects. Listing
  accepts only canonical `events-v1/YYYY-MM-DD/<event-uuid>.json` names, so
  console folder placeholders are ignored.
- Production Cloud Run sets `OBSERVE_EVENTS_BUCKET=drawexact-telemetry-events`
  through the deploy step in `cloudbuild.yaml`. Local `make run` leaves that
  variable unset so the process uses in-memory storage.
- Default ingest CORS origins, used when `OBSERVE_INGEST_ORIGINS` is unset:
  `https://drawexact.click`, `https://www.drawexact.click`,
  `https://app.drawexact.click`, `http://localhost:5173`, and
  `http://127.0.0.1:5173`. Override with `OBSERVE_INGEST_ORIGINS` as a
  comma-separated origin list when a preview origin must be allowed. For the
  Phase 8 `observe-pch` preview that list was set on Cloud Run to those
  defaults plus
  `https://drawexactdraw-git-observe-pch-peterhoward42s-projects.vercel.app`.
- `static/` remains gitignored. Cloud Build recreates it in the workspace
  before compilation, so the embed does not depend on committing generated
  assets or on a local source upload.
- No separately managed frontend hosting service for the initial design;
  revisit separate static hosting or a CDN only if traffic, caching, or
  operational requirements justify it (see high-level-architecture.md).
- Cold starts: a service scaled to zero may delay the initial page load;
  minimum instances are an option if this matters. Each static asset request
  invokes the service; that cost is accepted at current expected volumes.
- Local serving via `make run` is enough for development. Prefer structured
  unit and integration tests over depending on a full local cloud emulator.
  `make smoke-preflight` and `make smoke` exercise a supplied service URL;
  `make smoke-preflight-local` boots a local process for the non-mutating
  checks.
