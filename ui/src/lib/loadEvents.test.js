import { describe, it, expect } from 'vitest'
import { loadFixtureCorpusJson } from './testsupport/fixtures.js'
import { loadEvents } from './loadEvents.js'

describe('loadEvents', () => {
  it('returns a ready model for valid fixture JSON', async () => {
    const outcome = await loadEvents(async () => ({
      ok: true,
      status: 200,
      json: async () => loadFixtureCorpusJson(),
    }))

    expect(outcome.phase).toBe('ready')
    if (outcome.phase === 'ready') {
      expect(outcome.model?.visitsAll).toHaveLength(11)
    }
  })

  it('returns empty when the API returns an empty array', async () => {
    const outcome = await loadEvents(async () => ({
      ok: true,
      status: 200,
      json: async () => [],
    }))
    expect(outcome.phase).toBe('empty')
  })

  it('returns load_failed when the response is not ok', async () => {
    const outcome = await loadEvents(async () => ({
      ok: false,
      status: 503,
      json: async () => [],
    }))
    expect(outcome.phase).toBe('load_failed')
  })
})