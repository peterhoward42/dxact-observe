# Phase 10 smoke record

Production DrawExact after the Observe cutover, checked against the live
Observe service. This is the Phase 10 exit evidence for the production
smoke; the legacy-infrastructure retirement reminder remains for Pete.

## Deployments

DrawExact production (Vercel `main`, tip message
`route visits through observe without vercel analytics`):

`https://drawexact.click/`  
(`https://app.drawexact.click/` redirects there.)

Observe production (Cloud Run `dxact-observe-git`):

`https://dxact-observe-git-jmn77r24dq-ew.a.run.app`

Ingest is `POST /` on that Observe origin. Analysis is the same-origin Svelte
UI and `GET /api/events`.

## CORS

OPTIONS preflight from `https://drawexact.click` and
`https://app.drawexact.click` each returned `204` with a matching
`Access-Control-Allow-Origin`.

## Flows exercised

Opened production on the plain site address, then on a deep-link URL that
names an example (`?example=fibonacci apple logo conspiracy.dxt`). The
browser kept one `observe_proxy_user_id` across those loads. The production
bundle includes Observe emit (`Application opened`,
`dxact-observe-git-jmn77r24dq-ew.a.run.app`) and does not include
`@vercel/analytics`.

## Events received

After those visits, `GET /api/events` held four `Application opened`
envelopes only:

- `2026-12-04T10:59:13.415117Z` plain / editor — proxy `63c2aba9-…`
- `2026-12-04T11:44:31.517Z` plain / editor — proxy `86c5f269-…`
- `2026-12-04T12:32:27.686Z` plain / editor — proxy `d8cb0ace-…` (production plain)
- `2026-12-04T12:32:55.789Z` deep_link / editor — same proxy `d8cb0ace-…` (production deep link)

## Query outcomes

Against the Observe UI after that production traffic:

- Last seven UTC days: `2026-12-04` showed 4 visits and 3 unique users; earlier
  days in the window were empty.
- Unique users to date: `3`.
- Plain versus deep-link proportion to date:
  `3 of 4 visits arrived via a plain URL (1 deep link)`.
