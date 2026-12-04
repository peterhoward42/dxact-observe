# Access control

## As deployed today

- Event ingest (`POST /`) and the analysis UI are public HTTP endpoints on the
  Cloud Run service.
- Ingest relies on payload validation and CORS origin checks. That does not
  stop abuse such as large volumes of otherwise valid requests.
- The GCS bucket `drawexact-telemetry-events` is private. The Cloud Run runtime
  reaches it through its service account. No storage credentials live in this
  repository. Production selects the bucket with `OBSERVE_EVENTS_BUCKET`.

## Known gap

Rate limits, request size limits, and cloud-level quotas for public ingest are
not decided or implemented yet. HTTP method separation alone is not a security
boundary.
