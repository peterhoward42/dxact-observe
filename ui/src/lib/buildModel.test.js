import { describe, it, expect } from 'vitest'
import { buildModel } from './buildModel.js'
import { parseEnvelopes } from './parseEnvelopes.js'
import { loadFixtureCorpusJson } from './testsupport/fixtures.js'

describe('buildModel', () => {
  it('orders visits by time and groups by proxy user id', () => {
    const parsed = parseEnvelopes(loadFixtureCorpusJson())
    expect(parsed.ok).toBe(true)
    if (!parsed.ok) {
      return
    }

    const model = buildModel(parsed.envelopes)
    expect(model.visitsAll).toHaveLength(11)

    for (let i = 1; i < model.visitsAll.length; i++) {
      const prev = model.visitsAll[i - 1]
      const next = model.visitsAll[i]
      expect(prev.at <= next.at).toBe(true)
    }

    expect(model.visitsByUser.size).toBe(5)
    const userOne = model.visitsByUser.get(
      'a0000001-0000-4000-8000-000000000001',
    )
    expect(userOne).toBeDefined()
    expect(userOne).toHaveLength(4)
    for (const visit of userOne) {
      expect(visit.proxyUserId).toBe('a0000001-0000-4000-8000-000000000001')
    }
  })
})