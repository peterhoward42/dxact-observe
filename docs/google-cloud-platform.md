# Google Cloud Platform

- Use the Google Cloud project `drawexact-observe` (`drawexact-observe-516616`).
- Deploy one Go HTTP service on Cloud Run that uses the Functions Framework.
  The registered target is `Observe`, set for buildpacks in `project.toml`.
- Developer Connect watches GitHub `main` and starts the Cloud Build trigger
  in `europe-west2`. The trigger reads `cloudbuild.yaml` from the repository.
- That build stages the Svelte application with `make stage-ui-assets`, then
  builds and publishes a container with the Go buildpack, then updates the
  Cloud Run service `dxact-observe-git` in `europe-west1`.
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
