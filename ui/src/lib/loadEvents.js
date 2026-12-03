import { buildModel } from './buildModel.js'
import { parseEnvelopes } from './parseEnvelopes.js'

const EVENTS_URL = '/api/events'

/**
 * @typedef {'loading'|'load_failed'|'malformed'|'empty'|'ready'} LoadPhase
 */

/**
 * @typedef {object} LoadOutcome
 * @property {LoadPhase} phase
 * @property {string} [message]
 * @property {import('./buildModel.js').AnalysisModel} [model]
 */

/** @returns {Promise<LoadOutcome>} */
export async function loadEvents(fetchFn = fetch, eventsUrl = EVENTS_URL) {
  let response
  try {
    response = await fetchFn(eventsUrl)
  } catch {
    return {
      phase: 'load_failed',
      message: 'Could not reach the event API',
    }
  }

  if (!response.ok) {
    return {
      phase: 'load_failed',
      message: `Event API returned HTTP ${response.status}`,
    }
  }

  let data
  try {
    data = await response.json()
  } catch {
    return {
      phase: 'malformed',
      message: 'Event API response is not JSON',
    }
  }

  const parsed = parseEnvelopes(data)
  if (!parsed.ok) {
    return { phase: 'malformed', message: parsed.message }
  }

  if (parsed.envelopes.length === 0) {
    return { phase: 'empty' }
  }

  return { phase: 'ready', model: buildModel(parsed.envelopes) }
}