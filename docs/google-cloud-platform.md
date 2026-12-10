# Google Cloud Platform

Operational facts for the deployed service. Build and deploy behaviour lives in
`cloudbuild.yaml`, `project.toml`, and the Makefile.

## Project and service

- Google Cloud project: `drawexact-observe` (`drawexact-observe-516616`).
- Cloud Run service: `dxact-observe-git` in `europe-west1`.
- Functions Framework target: `Observe` (see `project.toml`).
- Developer Connect watches GitHub `main` and starts the Cloud Build trigger in
  `europe-west2`. The connected repository substitution is
  `_REPO_NAME=peterhoward42-dxact-observe`.
- Verified service URLs:
  `https://dxact-observe-git-jmn77r24dq-ew.a.run.app` and
  `https://dxact-observe-git-393303007482.europe-west1.run.app`.
- Build and runtime currently share the default Compute Engine service account
  `393303007482-compute@developer.gserviceaccount.com`.

## Storage and configuration

- Telemetry bucket: `drawexact-telemetry-events` (private; public access
  prevention on). Objects live under `events-v1/`.
- Production sets `OBSERVE_EVENTS_BUCKET=drawexact-telemetry-events`. Local
  `make run` leaves that unset and uses in-memory storage.
- Production sets `OBSERVE_INGEST_ORIGINS` on deploy to
  `https://drawexact.click,https://www.drawexact.click,https://app.drawexact.click`
  (see `cloudbuild.yaml`). Local `make run` leaves that unset and uses the
  default list, which adds the Vite dev origins `http://localhost:5173` and
  `http://127.0.0.1:5173`. Override with a comma-separated list when a preview
  origin must be allowed temporarily.