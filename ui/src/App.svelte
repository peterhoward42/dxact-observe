<script>
  import { onMount } from 'svelte'
  import { loadEvents } from './lib/loadEvents.js'
  import { QUERY_OPTIONS, runQuery, QUERY_IDS } from './lib/queries.js'
  import { utcToday } from './lib/reference.js'

  let { referenceToday = utcToday() } = $props()

  /** @type {import('./lib/loadEvents.js').LoadOutcome} */
  let loadState = $state({ phase: 'loading' })

  let selectedQueryId = $state(QUERY_IDS.daily)

  onMount(async () => {
    loadState = await loadEvents()
  })

  let resultText = $derived.by(() => {
    if (loadState.phase !== 'ready' || !loadState.model) {
      return ''
    }
    return runQuery(loadState.model, selectedQueryId, referenceToday)
  })
</script>

<main>
  <h1>DrawExact Observe</h1>

  {#if loadState.phase === 'loading'}
    <p class="status" role="status">Loading events…</p>
  {:else if loadState.phase === 'load_failed'}
    <p class="status error" role="alert">
      Failed to load events: {loadState.message}
    </p>
  {:else if loadState.phase === 'malformed'}
    <p class="status error" role="alert">
      Stored events could not be analysed: {loadState.message}
    </p>
  {:else if loadState.phase === 'empty'}
    <p class="status" role="status">No events stored yet.</p>
  {:else}
    <fieldset>
      <legend>Choose a query</legend>
      {#each QUERY_OPTIONS as option (option.id)}
        <label>
          <input
            type="radio"
            name="query"
            value={option.id}
            bind:group={selectedQueryId}
          />
          {option.label}
        </label>
      {/each}
    </fieldset>

    <section aria-live="polite">
      <h2>Result</h2>
      <pre class="result">{resultText}</pre>
    </section>
  {/if}
</main>

<style>
  main {
    font-family: system-ui, sans-serif;
    max-width: 40rem;
    margin: 2rem auto;
    padding: 0 1rem;
    line-height: 1.5;
  }

  fieldset {
    border: 1px solid #ccc;
    margin: 1rem 0;
    padding: 1rem;
  }

  label {
    display: block;
    margin: 0.5rem 0;
  }

  .status {
    color: #444;
  }

  .status.error {
    color: #8b0000;
  }

  .result {
    white-space: pre-wrap;
    background: #f6f6f6;
    padding: 1rem;
    border-radius: 4px;
  }
</style>