/** UTC calendar date used in tests with the Phase 1 fixture corpus. */
export const FIXTURE_REFERENCE_TODAY = '2026-12-03'

/** Today's date as a UTC YYYY-MM-DD string. */
export function utcToday() {
  return new Date().toISOString().slice(0, 10)
}