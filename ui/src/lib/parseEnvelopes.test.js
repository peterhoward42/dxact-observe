import { describe, it, expect } from 'vitest'
import { loadFixtureCorpusJson } from './testsupport/fixtures.js'
import { parseEnvelopes } from './parseEnvelopes.js'

describe('parseEnvelopes', () => {
  it('accepts the Phase 1 fixture corpus', () => {
    const data = loadFixtureCorpusJson()
    const result = parseEnvelopes(data)
    expect(result.ok).toBe(true)
    if (result.ok) {
      expect(result.envelopes).toHaveLength(11)
    }
  })

  it('rejects a non-array body', () => {
    const result = parseEnvelopes({})
    expect(result.ok).toBe(false)
    if (!result.ok) {
      expect(result.message).toMatch(/JSON array/)
    }
  })

  it('rejects an envelope with an unknown field', () => {
    const [first] = loadFixtureCorpusJson()
    const result = parseEnvelopes([{ ...first, extra: true }])
    expect(result.ok).toBe(false)
  })
})