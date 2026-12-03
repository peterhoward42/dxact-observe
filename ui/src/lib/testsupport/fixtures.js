import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const repoRoot = join(
  dirname(fileURLToPath(import.meta.url)),
  '..',
  '..',
  '..',
  '..',
)

/** @returns {unknown} */
export function loadFixtureCorpusJson() {
  const path = join(repoRoot, 'testdata', 'phase1-fixtures', 'events.json')
  return JSON.parse(readFileSync(path, 'utf8'))
}