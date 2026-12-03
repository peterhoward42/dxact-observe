/**
 * @typedef {import('./buildModel.js').AnalysisModel} AnalysisModel
 */

function parseUtcDate(isoDate) {
  const [y, m, d] = isoDate.split('-').map(Number)
  return new Date(Date.UTC(y, m - 1, d))
}

function formatUtcDate(date) {
  return date.toISOString().slice(0, 10)
}

function addUtcDays(date, days) {
  const copy = new Date(date.getTime())
  copy.setUTCDate(copy.getUTCDate() + days)
  return copy
}

/**
 * @typedef {object} DailyRow
 * @property {string} date
 * @property {number} visits
 * @property {number} uniqueUsers
 */

/** @returns {DailyRow[]} */
export function dailyVisitsAndUsers(model, referenceToday) {
  const end = parseUtcDate(referenceToday)
  const rows = []

  for (let offset = -6; offset <= 0; offset++) {
    const day = addUtcDays(end, offset)
    const date = formatUtcDate(day)
    const users = new Set()
    let visits = 0

    for (const visit of model.visitsAll) {
      const visitDay = formatUtcDate(visit.at)
      if (visitDay !== date) {
        continue
      }
      visits++
      users.add(visit.proxyUserId)
    }

    rows.push({ date, visits, uniqueUsers: users.size })
  }

  return rows
}

/** @returns {{ count: number }} */
export function uniqueUsersToDate(model) {
  return { count: model.visitsByUser.size }
}

/** @returns {{ plain: number, deepLink: number, total: number }} */
export function plainArrivalProportion(model) {
  let plain = 0
  let deepLink = 0
  for (const visit of model.visitsAll) {
    if (visit.arrival === 'plain') {
      plain++
    } else {
      deepLink++
    }
  }
  return { plain, deepLink, total: plain + deepLink }
}

export function formatDailyRows(rows) {
  return rows
    .map(
      (row) =>
        `${row.date}: ${row.visits} visits, ${row.uniqueUsers} unique users`,
    )
    .join('\n')
}

export function formatUniqueUsers(result) {
  return String(result.count)
}

export function formatPlainProportion(result) {
  if (result.total === 0) {
    return 'No visits recorded'
  }
  return `${result.plain} of ${result.total} visits arrived via a plain URL (${result.deepLink} deep link)`
}

export const QUERY_IDS = {
  daily: 'daily',
  uniqueUsers: 'unique_users',
  plainProportion: 'plain_proportion',
}

export const QUERY_OPTIONS = [
  {
    id: QUERY_IDS.daily,
    label:
      'How many visits and unique users were there on each of the last seven UTC days?',
  },
  {
    id: QUERY_IDS.uniqueUsers,
    label: 'How many unique users have there been to date?',
  },
  {
    id: QUERY_IDS.plainProportion,
    label:
      'What proportion of visits arrived through a plain URL rather than a deep link, to date?',
  },
]

/** @param {AnalysisModel} model */
export function runQuery(model, queryId, referenceToday) {
  switch (queryId) {
    case QUERY_IDS.daily:
      return formatDailyRows(dailyVisitsAndUsers(model, referenceToday))
    case QUERY_IDS.uniqueUsers:
      return formatUniqueUsers(uniqueUsersToDate(model))
    case QUERY_IDS.plainProportion:
      return formatPlainProportion(plainArrivalProportion(model))
    default:
      return ''
  }
}