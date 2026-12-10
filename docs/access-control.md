# Access control

## As deployed today

- Event ingest (`POST /`) and the analysis UI are public HTTP endpoints on the
  Cloud Run service.
- Ingest accepts only requests whose `Origin` header matches
  `OBSERVE_INGEST_ORIGINS`. Production sets that list to the DrawExact production
  sites only (`https://drawexact.click`, `https://www.drawexact.click`, and
  `https://app.drawexact.click`). Missing `Origin`, unknown origins, and
  localhost are rejected with HTTP 403 before the body is read or stored.
- Payload validation and request size limits still apply after the origin gate.
  They do not stop abuse such as large volumes of otherwise valid browser
  traffic from an allowed origin.
- The GCS bucket `drawexact-telemetry-events` is private. The Cloud Run runtime
  reaches it through its service account. No storage credentials live in this
  repository. Production selects the bucket with `OBSERVE_EVENTS_BUCKET`.

## Local development

When `OBSERVE_INGEST_ORIGINS` is unset, the service allows the production
DrawExact origins plus `http://localhost:5173` and `http://127.0.0.1:5173` so a
local DrawExact dev server can post to `make run`. The same missing-`Origin`
rule applies locally: curl or scripts must send an allowed `Origin` header to
ingest.

## Known gap

Rate limits, request size limits, and cloud-level quotas for public ingest are
not decided or implemented yet. HTTP method separation alone is not a security
boundary.