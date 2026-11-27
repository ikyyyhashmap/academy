<script lang="ts">
  import type { Unit } from '../types/domain';
  import Icon from './Icon.svelte';
  import { renderLessonMarkdown, safeSetHTML } from '../utils/sanitize';
  import { store } from '../stores/mockStore.svelte';

  interface Props {
    unit: Unit;
  }

  let { unit }: Props = $props();

  let proseEl = $state<HTMLDivElement | null>(null);
  let checkpointInputs = $state<Record<string, string>>({});
  let checkpointErrors = $state<Record<string, string>>({});

  $effect(() => {
    const target = proseEl;
    const md = unit.markdown;
    if (!target) return;

    let cancelled = false;
    void (async () => {
      const html = await renderLessonMarkdown(md);
      if (!cancelled && target) {
        await safeSetHTML(target, html);
      }
    })();

    return () => {
      cancelled = true;
    };
  });

  function checkAnswer(cpId: string): void {
    const val = checkpointInputs[cpId] ?? '';
    const ok = store.submitCheckpoint(unit.slug, cpId, val);
    checkpointErrors[cpId] = ok ? '' : 'Value does not match expected checkpoint output.';
  }

  const hints = $derived(unit.ctf?.hints ?? unit.network?.hints ?? []);
</script>

<div class="lesson-pane scroller">
  <div class="lesson-meta">
    <span class="badge font-mono">{unit.category}</span>
    <span class="badge font-mono" class:badge-pass={unit.difficulty === 'easy'} class:badge-warn={unit.difficulty === 'medium'} class:badge-fail={unit.difficulty === 'hard'}>
      {unit.difficulty}
    </span>
    <span class="badge font-mono tabular-nums">{unit.points} pts</span>
    {#if unit.courseName}
      <span class="text-xs text-[var(--text-muted)] truncate">{unit.courseName}</span>
    {/if}
  </div>

  <div bind:this={proseEl} class="lesson-prose"></div>

  {#if unit.code}
    <details class="lesson-disclosure" open>
      <summary>Constraints & Sandbox Limits</summary>
      <ul class="constraints-list font-mono">
        {#each unit.code.constraints as c (c)}
          <li>{c}</li>
        {/each}
        <li>Time Limit: {unit.code.timeLimitMs} ms | Memory: {unit.code.memoryLimitMb} MB (`nsjail --network none`)</li>
      </ul>
    </details>
  {/if}

  {#if unit.ctf?.artifacts.length}
    <section class="lesson-section" aria-label="Challenge Artifacts">
      <h3 class="section-heading">Challenge Artifacts</h3>
      <div class="artifacts-list">
        {#each unit.ctf.artifacts as art (art.name)}
          <div class="artifact-row">
            <div class="min-w-0">
              <div class="font-mono text-xs font-semibold truncate">{art.name}</div>
              <div class="text-xs text-[var(--text-muted)] truncate">{art.description} ({art.size})</div>
            </div>
            <button
              type="button"
              class="btn"
              onclick={() => store.downloadArtifact(art.name, art.mockContent)}
            >
              <Icon name="download" size={14} />
              <span>Download</span>
            </button>
          </div>
        {/each}
      </div>
    </section>
  {/if}

  {#if unit.ctf?.checkpoints.length}
    <section class="lesson-section" aria-label="Interactive Checkpoints">
      <h3 class="section-heading">Section Checkpoints</h3>
      {#each unit.ctf.checkpoints as cp (cp.id)}
        {@const solved = store.checkpointSolved[`${unit.slug}:${cp.id}`]}
        <div class="checkpoint-card">
          <div class="text-xs font-medium mb-2">{cp.prompt}</div>
          <div class="flex gap-2">
            <input
              type="text"
              class="field-input font-mono flex-1"
              placeholder={cp.placeholder}
              value={checkpointInputs[cp.id] ?? ''}
              disabled={solved}
              oninput={(e) => {
                checkpointInputs[cp.id] = e.currentTarget.value;
              }}
            />
            <button
              type="button"
              class="btn"
              class:btn-primary={!solved}
              disabled={solved}
              onclick={() => checkAnswer(cp.id)}
            >
              {solved ? 'Verified' : 'Verify'}
            </button>
          </div>
          {#if checkpointErrors[cp.id]}
            <div class="text-xs text-[var(--status-fail)] mt-1">{checkpointErrors[cp.id]}</div>
          {/if}
        </div>
      {/each}
    </section>
  {/if}

  {#if hints.length}
    <details class="lesson-disclosure">
      <summary>Hints ({hints.length})</summary>
      <ol class="hints-list">
        {#each hints as hint (hint)}
          <li>{hint}</li>
        {/each}
      </ol>
    </details>
  {/if}
</div>

<style>
  .lesson-pane {
    block-size: 100%;
    overflow-y: auto;
    padding: 1rem 1.15rem;
    background: var(--bg-surface);
  }

  .lesson-meta {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.4rem;
    margin-block-end: 0.85rem;
    padding-block-end: 0.65rem;
    border-block-end: 1px solid var(--border);
  }

  .lesson-section {
    margin-block-start: 1.1rem;
    padding-block-start: 0.85rem;
    border-block-start: 1px solid var(--border);
  }

  .section-heading {
    margin: 0 0 0.5rem;
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-muted);
  }

  .artifacts-list {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
  }

  .artifact-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.5rem 0.65rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
  }

  .checkpoint-card {
    padding: 0.65rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
    margin-block-end: 0.5rem;
  }

  .lesson-disclosure {
    margin-block-start: 0.9rem;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-elevated);
    padding: 0.5rem 0.75rem;
  }

  .lesson-disclosure summary {
    cursor: pointer;
    font-size: 12.5px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .constraints-list,
  .hints-list {
    margin: 0.55rem 0 0.2rem;
    padding-inline-start: 1.2rem;
    font-size: 12px;
    color: var(--text-muted);
  }
</style>
