import { describe, it, beforeEach, afterEach, expect } from 'vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import App from './App.svelte'
import { FIXTURE_REFERENCE_TODAY } from './lib/reference.js'
import { loadFixtureCorpusJson } from './lib/testsupport/fixtures.js'

describe('App', () => {
  /** @type {typeof globalThis.fetch | undefined} */
  let originalFetch

  beforeEach(() => {
    originalFetch = globalThis.fetch
    globalThis.fetch = async () =>
      /** @type {Response} */ ({
        ok: true,
        status: 200,
        json: async () => loadFixtureCorpusJson(),
      })
  })

  afterEach(() => {
    cleanup()
    globalThis.fetch = originalFetch
  })

  it('shows fixture-derived answers for all three queries', async () => {
    const user = userEvent.setup()
    render(App, { props: { referenceToday: FIXTURE_REFERENCE_TODAY } })

    await waitFor(() => {
      expect(
        screen.getByText(/2026-11-27: 2 visits, 2 unique users/u),
      ).toBeInTheDocument()
    })

    await user.click(
      screen.getByRole('radio', { name: /unique users have there been/i }),
    )
    await waitFor(() => {
      expect(screen.getByText(/^5$/u)).toBeInTheDocument()
    })

    await user.click(
      screen.getByRole('radio', { name: /plain URL rather than a deep link/i }),
    )
    await waitFor(() => {
      expect(screen.getByText(/7 of 11 visits/u)).toBeInTheDocument()
    })
  })

  it('shows a load failure state', async () => {
    globalThis.fetch = async () =>
      /** @type {Response} */ ({
        ok: false,
        status: 500,
        json: async () => [],
      })

    render(App, { props: { referenceToday: FIXTURE_REFERENCE_TODAY } })

    await waitFor(() => {
      expect(screen.getByRole('alert').textContent).toContain('HTTP 500')
    })
  })

  it('shows an empty state', async () => {
    globalThis.fetch = async () =>
      /** @type {Response} */ ({
        ok: true,
        status: 200,
        json: async () => [],
      })

    render(App, { props: { referenceToday: FIXTURE_REFERENCE_TODAY } })

    await waitFor(() => {
      expect(screen.getByText(/No events stored yet/i)).toBeInTheDocument()
    })
  })

  it('shows a malformed data state', async () => {
    globalThis.fetch = async () =>
      /** @type {Response} */ ({
        ok: true,
        status: 200,
        json: async () => [{ time: 'bad', type: 'Application opened' }],
      })

    render(App, { props: { referenceToday: FIXTURE_REFERENCE_TODAY } })

    await waitFor(() => {
      expect(screen.getByRole('alert').textContent).toMatch(
        /could not be analysed/i,
      )
    })
  })
})