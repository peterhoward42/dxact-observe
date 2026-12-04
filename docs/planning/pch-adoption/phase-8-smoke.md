# Phase 8 smoke record

This note records the first live DrawExact → Observe path on the
`observe-pch` preview. It is the Phase 8 exit evidence: preview URLs, the
flows exercised, the event type received, and that the three Svelte queries
moved with that traffic.

## Deployments

DrawExact preview (Vercel, `observe-pch`):

`https://drawexactdraw-git-observe-pch-peterhoward42s-projects.vercel.app/`

Observe production (Cloud Run `dxact-observe-git`):

`https://dxact-observe-git-jmn77r24dq-ew.a.run.app`  
(also `https://dxact-observe-git-393303007482.europe-west1.run.app`)

Ingest is `POST /` on that Observe origin. Analysis is the same-origin Svelte
UI and `GET /api/events`.

## CORS

Cloud Run was given `OBSERVE_INGEST_ORIGINS` containing the production and
local defaults plus the preview origin
`https://drawexactdraw-git-observe-pch-peterhoward42s-projects.vercel.app`.
An OPTIONS preflight from that origin returned `204` with a matching
`Access-Control-Allow-Origin`; an unknown origin still returned `403`. The
preview’s R2 asset CORS was configured separately so the app could launch.

## Flows exercised

Pete opened the preview on the plain site address and on a deep-link URL that
names an example (`?example=…`). He confirmed the path worked end to end:
events persisted, the Observe UI showed them, and the three first queries
changed with the new visits.

## Events received

`GET /api/events` after that check held `Application opened` envelopes only,
which is the Phase 1 contract. A live preview visit at
`2026-12-04T11:44:31.517Z` had `arrival: plain`, `experience: editor`, and
proxy user id `86c5f269-6b49-4969-b61f-21c5e5ec9ff3`. An earlier envelope at
`2026-12-04T10:59:13.415117Z` used a different proxy user id
(`63c2aba9-62b0-41d3-b970-4ebb464179d5`), which matches the requirement that
distinct browser profiles mint distinct ids. Within one browser the client
reuses `observe_proxy_user_id` in localStorage; Pete treated that as stable
across reloads of the same profile. Deep-link arrivals were part of his
exercised flows and query check; they are not separately itemised in the API
snapshot above.

## Query outcomes

Against the Observe UI after the preview traffic, Pete confirmed the three
first queries reflected the new visits: daily visits and unique users for the
last seven UTC days, unique users to date, and the plain-versus-deep-link
arrival proportion to date. No discrepancy was left open before Phase 9
removal of the old telemetry path.
