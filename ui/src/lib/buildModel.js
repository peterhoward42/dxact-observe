/**
 * @typedef {object} VisitEvent
 * @property {string} time
 * @property {Date} at
 * @property {string} proxyUserId
 * @property {'plain'|'deep_link'} arrival
 */

/**
 * @typedef {object} AnalysisModel
 * @property {VisitEvent[]} visitsAll
 * @property {Map<string, VisitEvent[]>} visitsByUser
 */

function compareVisits(a, b) {
  const byTime = a.at - b.at
  if (byTime !== 0) {
    return byTime
  }
  return a.time.localeCompare(b.time)
}

/** Build the in-memory analysis model: visits sorted by time, grouped by user. */
export function buildModel(envelopes) {
  const visitsAll = envelopes
    .map((env) => ({
      time: env.time,
      at: env.at,
      proxyUserId: env.proxyUserId,
      arrival: env.params.arrival,
    }))
    .sort(compareVisits)

  const visitsByUser = new Map()
  for (const visit of visitsAll) {
    let list = visitsByUser.get(visit.proxyUserId)
    if (!list) {
      list = []
      visitsByUser.set(visit.proxyUserId, list)
    }
    list.push(visit)
  }

  return { visitsAll, visitsByUser }
}