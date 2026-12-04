#  Access control

## Event ingestion

- A public endpoint
- Guarded only by the silent rejection of suspicious looking payloads
- Payload validation alone will not protect against abuse such as large
  volumes of otherwise valid requests. Rate limiting, request size limits
  and cloud-level quotas may need consideration before deployment; they
  are not decided or implemented yet.
- If public GET access requires an unauthenticated function, POST ingestion
  still needs its own authentication or request verification as appropriate.
  HTTP method separation alone is not a security boundary.

## UI serving

- A public endpoint

## Storage access

- The GCS bucket `drawexact-telemetry-events` requires authentication.
  Public access prevention is enforced on the bucket.
- The Cloud Run runtime reaches the bucket through its service account and
  Application Default Credentials. No storage credentials are stored in the
  repository.
- Production selects the bucket with the non-secret environment variable
  `OBSERVE_EVENTS_BUCKET`. The runtime service account has bucket-level
  `roles/storage.objectUser`.
