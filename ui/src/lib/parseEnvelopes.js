const SCHEMA_VERSION = 1
const TYPE_APPLICATION_OPENED = 'Application opened'
const ALLOWED_ARRIVALS = new Set(['plain', 'deep_link'])
const ALLOWED_EXPERIENCES = new Set(['viewer', 'editor'])

const UUID_RE =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

function parseEventTime(value) {
  if (typeof value !== 'string' || !value.endsWith('Z')) {
    throw new Error('time must be RFC 3339 UTC with a Z suffix')
  }
  const at = new Date(value)
  if (Number.isNaN(at.getTime())) {
    throw new Error('time must be RFC 3339 UTC with a Z suffix')
  }
  return { at, time: value }
}

function parseApplicationOpenedParams(params) {
  if (params === null || typeof params !== 'object' || Array.isArray(params)) {
    throw new Error('Application opened params must be a JSON object')
  }
  const { arrival, experience } = params
  if (!ALLOWED_ARRIVALS.has(arrival)) {
    throw new Error('Application opened params: arrival is required')
  }
  if (!ALLOWED_EXPERIENCES.has(experience)) {
    throw new Error('Application opened params: experience is required')
  }
  return { arrival, experience }
}

function parseOneEnvelope(raw, index) {
  if (raw === null || typeof raw !== 'object' || Array.isArray(raw)) {
    throw new Error(`event ${index}: must be a JSON object`)
  }

  const keys = Object.keys(raw)
  const allowedKeys = new Set([
    'time',
    'type',
    'proxy_user_id',
    'schema_version',
    'params',
  ])
  for (const key of keys) {
    if (!allowedKeys.has(key)) {
      throw new Error(`event ${index}: unknown field ${key}`)
    }
  }

  const { time, type, proxy_user_id, schema_version, params } = raw

  const { at, time: timeRaw } = parseEventTime(time)
  if (typeof type !== 'string' || type === '') {
    throw new Error(`event ${index}: type must be non-empty`)
  }
  if (type !== TYPE_APPLICATION_OPENED) {
    throw new Error(`event ${index}: unsupported event type ${type}`)
  }
  if (typeof proxy_user_id !== 'string' || !UUID_RE.test(proxy_user_id)) {
    throw new Error(`event ${index}: proxy_user_id must be a UUID`)
  }
  if (schema_version !== SCHEMA_VERSION) {
    throw new Error(`event ${index}: schema_version must be ${SCHEMA_VERSION}`)
  }

  const openedParams = parseApplicationOpenedParams(params)

  return {
    at,
    time: timeRaw,
    type,
    proxyUserId: proxy_user_id,
    schemaVersion: schema_version,
    params: openedParams,
  }
}

/**
 * Validate a JSON array of stored envelopes from GET /api/events.
 * @returns {{ ok: true, envelopes: object[] } | { ok: false, message: string }}
 */
export function parseEnvelopes(data) {
  if (!Array.isArray(data)) {
    return { ok: false, message: 'Server response must be a JSON array' }
  }

  const envelopes = []
  try {
    for (let i = 0; i < data.length; i++) {
      envelopes.push(parseOneEnvelope(data[i], i))
    }
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    return { ok: false, message }
  }

  return { ok: true, envelopes }
}