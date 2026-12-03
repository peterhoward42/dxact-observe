import { describe, it, expect } from 'vitest'
import { buildModel } from './buildModel.js'
import { parseEnvelopes } from './parseEnvelopes.js'
import { FIXTURE_REFERENCE_TODAY } from './reference.js'
import { loadFixtureCorpusJson } from './testsupport/fixtures.js'
import {
  dailyVisitsAndUsers,
  plainArrivalProportion,
  uniqueUsersToDate,
} from './queries.js'

function fixtureModel() {
  const parsed = parseEnvelopes(loadFixtureCorpusJson())
  expect(parsed.ok).toBe(true)
  if (!parsed.ok) {
    throw new Error('fixture parse failed')
  }
  return buildModel(parsed.envelopes)
}

describe('queries on Phase 1 fixtures', () => {
  it('query 1 — daily visits and unique users', () => {
    const model = fixtureModel()
    const rows = dailyVisitsAndUsers(model, FIXTURE_REFERENCE_TODAY)

    expect(rows).toHaveLength(7)
    const want = {
      '2026-11-27': { visits: 2, uniqueUsers: 2 },
      '2026-11-28': { visits: 1, uniqueUsers: 1 },
      '2026-11-29': { visits: 1, uniqueUsers: 1 },
      '2026-11-30': { visits: 1, uniqueUsers: 1 },
      '2026-12-01': { visits: 2, uniqueUsers: 2 },
      '2026-12-02': { visits: 1, uniqueUsers: 1 },
      '2026-12-03': { visits: 2, uniqueUsers: 2 },
    }

    for (const row of rows) {
      const expected = want[row.date]
      expect(expected).toBeDefined()
      expect(row.visits).toBe(expected.visits)
      expect(row.uniqueUsers).toBe(expected.uniqueUsers)
    }
  })

  it('query 2 — unique users to date', () => {
    const model = fixtureModel()
    expect(uniqueUsersToDate(model).count).toBe(5)
  })

  it('query 3 — plain arrival proportion', () => {
    const model = fixtureModel()
    const stats = plainArrivalProportion(model)
    expect(stats.plain).toBe(7)
    expect(stats.deepLink).toBe(4)
    expect(stats.total).toBe(11)
  })
})